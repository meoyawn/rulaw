#include "engine.h"

#include <dispatch/dispatch.h>
#include <dlfcn.h>
#include <fcntl.h>
#include <libgen.h>
#include <pthread.h>
#include <stdlib.h>
#include <string.h>
#include <sys/mman.h>
#include <sys/param.h>
#include <sys/stat.h>
#include <unistd.h>

#include "ggml-backend.h"

static pthread_mutex_t errors_lock = PTHREAD_MUTEX_INITIALIZER;
static char errors[2048];

static void keep_errors(enum ggml_log_level level, const char * text, void * data) {
    (void) data;
    if (level != GGML_LOG_LEVEL_ERROR) {
        return;
    }
    pthread_mutex_lock(&errors_lock);
    strlcat(errors, text, sizeof errors);
    pthread_mutex_unlock(&errors_lock);
}

void engine_errors(char * out, size_t size) {
    pthread_mutex_lock(&errors_lock);
    strlcpy(out, errors, size);
    errors[0] = 0;
    pthread_mutex_unlock(&errors_lock);
}

void engine_init(void) {
    llama_log_set(keep_errors, NULL);
    // The compute backends lie next to the llama library.
    Dl_info library;
    char directory[MAXPATHLEN];
    if (dladdr((const void *) llama_backend_init, &library) && dirname_r(library.dli_fname, directory)) {
        ggml_backend_load_all_from_path(directory);
    }
    llama_backend_init();
}

// Reads the parts of a file that are not in the system's file cache. Without it
// the GPU faults the model in piece by piece, which takes twice as long. Purely
// an optimization, so every failure is ignored.
static void read_ahead(const char * path) {
    enum { chunk = 8 << 20 };
    const size_t page = (size_t) getpagesize();
    struct stat info;
    int file = open(path, O_RDONLY);
    if (file < 0) {
        return;
    }
    if (fstat(file, &info) == 0 && info.st_size > 0) {
        const size_t size = (size_t) info.st_size;
        void * mapped = mmap(NULL, size, PROT_READ, MAP_SHARED, file, 0);
        char * cached = calloc((size + page - 1) / page, 1);
        if (mapped != MAP_FAILED && cached && mincore(mapped, size, cached) == 0) {
            dispatch_apply((size + chunk - 1) / chunk, DISPATCH_APPLY_AUTO, ^(size_t i) {
                const size_t start = i * chunk;
                const size_t length = MIN((size_t) chunk, size - start);
                size_t known = 0;
                while (known < length && (cached[(start + known) / page] & MINCORE_INCORE)) {
                    known += page;
                }
                char * buffer = known < length ? malloc(length) : NULL;
                if (buffer) {
                    (void) pread(file, buffer, length, (off_t) start);
                    free(buffer);
                }
            });
        }
        free(cached);
        if (mapped != MAP_FAILED) {
            munmap(mapped, size);
        }
    }
    close(file);
}

struct llama_model * engine_load(const char * path) {
    read_ahead(path);
    struct llama_model_params params = llama_model_default_params();
    params.n_gpu_layers = -1;
    return llama_model_load_from_file(path, params);
}

struct llama_context * engine_context(struct llama_model * model, enum llama_pooling_type pooling,
                                      uint32_t tokens, uint32_t texts) {
    struct llama_context_params params = llama_context_default_params();
    params.n_ctx = params.n_batch = params.n_ubatch = tokens;
    params.n_seq_max = texts;
    params.kv_unified = true; // texts of different length share one buffer
    params.pooling_type = pooling;
    params.embeddings = true;
    return llama_init_from_model(model, params);
}

int engine_embed(struct llama_context * context, const llama_token * tokens,
                 const int32_t * lengths, int32_t texts) {
    llama_memory_t memory = llama_get_memory(context);
    if (memory) {
        llama_memory_clear(memory, true);
    }
    struct llama_batch_ext * batch = llama_batch_ext_init(context);
    int status = 0;
    for (int32_t text = 0; text < texts && status == 0; text++) {
        for (llama_pos position = 0; position < lengths[text]; position++) {
            int32_t index = llama_batch_ext_add_token(batch, text, *tokens++);
            if (index < 0 || !llama_batch_ext_set_pos(batch, index, &position) ||
                !llama_batch_ext_set_output_embd(batch, index, true)) {
                status = -100;
                break;
            }
        }
    }
    if (status == 0) {
        status = llama_process(context, LLAMA_PROCESS_TYPE_DECODE, batch);
    }
    llama_batch_ext_free(batch);
    return status;
}
