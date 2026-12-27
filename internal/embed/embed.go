// Package embed turns text into vectors. The model runs inside the calling
// process on the GPU, through the llama.cpp library in the llama directory:
// no server, nothing stays in memory after the program exits.
package embed

/*
#cgo CFLAGS: -I${SRCDIR}/llama/include
#cgo LDFLAGS: -L${SRCDIR}/llama/lib -lllama -lggml -lggml-base -Wl,-rpath,${SRCDIR}/llama/lib
#include <stdlib.h>
#include "engine.h"
*/
import "C"

import (
	"context"
	"errors"
	"fmt"
	"math"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"unsafe"
)

// Model describes how vectors in a knowledge base were made. The builder
// saves it there, and the reader embeds questions the same way.
type Model struct {
	File        string `json:"file"`         // name inside the models directory
	QueryPrefix string `json:"query_prefix"` // put before questions, not before documents
	Pooling     string `json:"pooling"`
}

const (
	maxTextTokens  = 2048
	maxBatchTokens = 4096
	maxBatchTexts  = 16
	minContext     = 512
)

// Embedder loads the model on first use and keeps it until Close.
type Embedder struct {
	path  string
	model Model

	mu      sync.Mutex // a llama context serves one call at a time
	weights *C.struct_llama_model
	context *C.struct_llama_context
	tokens  int // capacity of context
}

// New prepares an embedder; nothing is loaded until the first text.
func New(dir string, model Model) *Embedder {
	return &Embedder{path: filepath.Join(dir, "models", model.File), model: model}
}

// Question embeds a search question.
func (e *Embedder) Question(ctx context.Context, text string) ([]float32, error) {
	vectors, err := e.Documents(ctx, []string{e.model.QueryPrefix + text})
	if err != nil {
		return nil, err
	}
	return vectors[0], nil
}

// Documents embeds fragments as they are. Vectors are L2-normalized.
func (e *Embedder) Documents(ctx context.Context, texts []string) ([][]float32, error) {
	e.mu.Lock()
	defer e.mu.Unlock()
	if err := e.load(); err != nil {
		return nil, err
	}
	vectors := make([][]float32, 0, len(texts))
	var tokens []C.llama_token
	var lengths []C.int32_t
	flush := func() error {
		if err := ctx.Err(); err != nil {
			return err
		}
		made, err := e.compute(tokens, lengths)
		vectors = append(vectors, made...)
		tokens, lengths = tokens[:0], lengths[:0]
		return err
	}
	for _, text := range texts {
		next, err := e.tokenize(text)
		if err != nil {
			return nil, err
		}
		if len(lengths) == maxBatchTexts || len(tokens)+len(next) > maxBatchTokens {
			if err := flush(); err != nil {
				return nil, err
			}
		}
		tokens, lengths = append(tokens, next...), append(lengths, C.int32_t(len(next)))
	}
	if len(lengths) > 0 {
		if err := flush(); err != nil {
			return nil, err
		}
	}
	return vectors, nil
}

// Close frees the model.
func (e *Embedder) Close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.context != nil {
		C.llama_free(e.context)
		e.context, e.tokens = nil, 0
	}
	if e.weights != nil {
		C.llama_model_free(e.weights)
		e.weights = nil
	}
}

var initialize = sync.OnceFunc(func() { C.engine_init() })

func (e *Embedder) load() error {
	if e.weights != nil {
		return nil
	}
	if _, err := os.Stat(e.path); err != nil {
		return fmt.Errorf("model file: %w", err)
	}
	initialize()
	path := C.CString(e.path)
	defer C.free(unsafe.Pointer(path))
	if e.weights = C.engine_load(path); e.weights == nil {
		return engineError("load " + e.path)
	}
	return nil
}

func (e *Embedder) tokenize(text string) ([]C.llama_token, error) {
	if text == "" {
		return nil, errors.New("cannot embed an empty text")
	}
	source := C.CString(text)
	defer C.free(unsafe.Pointer(source))
	tokens := make([]C.llama_token, maxTextTokens)
	n := C.llama_tokenize(C.llama_model_get_vocab(e.weights), source, C.int32_t(len(text)),
		&tokens[0], C.int32_t(len(tokens)), true, true)
	if n <= 0 {
		return nil, fmt.Errorf("text of %d tokens does not fit in %d: %.80q", -n, maxTextTokens, text)
	}
	return tokens[:n], nil
}

func (e *Embedder) compute(tokens []C.llama_token, lengths []C.int32_t) ([][]float32, error) {
	if err := e.fit(len(tokens)); err != nil {
		return nil, err
	}
	if status := C.engine_embed(e.context, &tokens[0], &lengths[0], C.int32_t(len(lengths))); status != 0 {
		return nil, engineError(fmt.Sprintf("embed %d texts of %d tokens: status %d", len(lengths), len(tokens), status))
	}
	size := int(C.llama_model_n_embd_out(e.weights))
	vectors := make([][]float32, len(lengths))
	for i := range vectors {
		raw := C.llama_get_embeddings_seq(e.context, C.llama_seq_id(i))
		if raw == nil {
			return nil, engineError(fmt.Sprintf("no vector for text %d of %d", i+1, len(lengths)))
		}
		vector, err := normalized(unsafe.Slice((*float32)(unsafe.Pointer(raw)), size))
		if err != nil {
			return nil, err
		}
		vectors[i] = vector
	}
	return vectors, nil
}

// fit makes the context large enough: a question needs far less memory than a
// batch of articles.
func (e *Embedder) fit(tokens int) error {
	if tokens <= e.tokens {
		return nil
	}
	pooling, known := map[string]C.enum_llama_pooling_type{
		"mean": C.LLAMA_POOLING_TYPE_MEAN, "cls": C.LLAMA_POOLING_TYPE_CLS, "last": C.LLAMA_POOLING_TYPE_LAST,
	}[e.model.Pooling]
	if !known {
		return fmt.Errorf("unknown pooling %q of model %s", e.model.Pooling, e.model.File)
	}
	capacity := minContext
	for capacity < tokens {
		capacity *= 2
	}
	if e.context != nil {
		C.llama_free(e.context)
		e.tokens = 0
	}
	if e.context = C.engine_context(e.weights, pooling, C.uint32_t(capacity), maxBatchTexts); e.context == nil {
		return engineError(fmt.Sprintf("prepare %s for %d tokens", e.model.File, capacity))
	}
	e.tokens = capacity
	return nil
}

func normalized(raw []float32) ([]float32, error) {
	var sum float64
	for _, v := range raw {
		sum += float64(v) * float64(v)
	}
	length := math.Sqrt(sum)
	if length == 0 || math.IsNaN(length) || math.IsInf(length, 0) {
		return nil, fmt.Errorf("the model returned a vector of length %v", length)
	}
	vector := make([]float32, len(raw))
	for i, v := range raw {
		vector[i] = float32(float64(v) / length)
	}
	return vector, nil
}

// engineError adds what llama.cpp logged about the failure.
func engineError(action string) error {
	var buffer [2048]C.char
	C.engine_errors(&buffer[0], C.size_t(len(buffer)))
	return fmt.Errorf("%s: %s", action, strings.TrimSpace(C.GoString(&buffer[0])))
}
