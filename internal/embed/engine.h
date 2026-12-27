// Thin C layer over llama.cpp: everything that would otherwise cross the
// Go/C boundary once per token, and the error log.
#include <stddef.h>
#include "llama.h"

// Loads the compute backends; call once per process.
void engine_init(void);

// Copies the error messages logged since the last call.
void engine_errors(char * out, size_t size);

struct llama_model * engine_load(const char * path);

struct llama_context * engine_context(struct llama_model * model, enum llama_pooling_type pooling,
                                      uint32_t tokens, uint32_t texts);

// Computes one vector per text. tokens holds all texts back to back, lengths
// their sizes. Returns 0 on success; read vectors with llama_get_embeddings_seq.
int engine_embed(struct llama_context * context, const llama_token * tokens,
                 const int32_t * lengths, int32_t texts);
