# Retrieval components for prose and what they cost (state: 27 December 2026)

Conventions used below. **[V]** = vendor-reported or self-reported by the model's authors. **[I]** = independent of the vendor of the tested component. Scores are nDCG@10 ×100 unless said otherwise. Corpus for all cost maths: 25–30 million tokens in 150,000 fragments (about 170–200 tokens each). "Derived" = arithmetic done for these notes from a cited number. Prices and limits were read on 27 December 2026.

## 1. Current leaders: embeddings, rerankers, learned sparse, late interaction

### Takeaway

Open weights now match or beat closed APIs on dense retrieval: Nemotron-3-Embed-8B and Octen-Embedding-8B are level with voyage-4-large, and the 0.3–1.2B class is 5–10 points behind. The best evidence for Russian prose, from an independent test, is that Qwen3-Embedding 4B/8B clearly beats BM25, the 0.6B version only slightly, and small rerankers can make a strong ranking worse.

### Cited Findings

**Russian, independent: the most relevant single table found.** NeuCLIRBench (November 2025, [I], news articles, about 150 queries, nDCG@20) — [NeuCLIRBench](https://arxiv.org/abs/2511.14758)

| System | Russian | Average of Chinese, Russian, Persian, English |
|---|---|---|
| BM25 | 0.408 | 0.385 |
| BGE-M3 sparse | 0.289 | 0.319 |
| multilingual E5 large | 0.309 | 0.318 |
| Qwen3-Embedding-0.6B | 0.431 | 0.439 |
| PLAID-X (late interaction) | 0.450 | 0.447 |
| MILCO (learned sparse) | 0.461 | 0.449 |
| Arctic-Embed-L v2 | 0.454 | 0.458 |
| Jina v3 | 0.469 | 0.460 |
| Qwen3-Embedding-4B | 0.519 | 0.510 |
| Qwen3-Embedding-8B | 0.526 | 0.516 |
| RRF fusion of PLAID-X + MILCO + Qwen3-8B | 0.564 | 0.558 |
| fusion, then Qwen3-Reranker-0.6B | 0.513 (worse) | 0.497 (worse) |
| fusion, then Jina reranker | 0.506 (worse) | 0.511 (worse) |
| fusion, then Qwen3-Reranker-4B | 0.580 | 0.563 |
| fusion, then Qwen3-Reranker-8B | 0.597 | 0.581 |
| fusion, then Rank1 | 0.604 | 0.596 |
| fusion, then Rank-K (listwise, reasoning) | 0.642 | 0.623 |

- Caveat on that table: weaker systems have many unjudged documents in their top 20 (BGE-M3 sparse 65% judged, multilingual E5 69%, Qwen3-8B 95% on Russian), so their scores are understated — [NeuCLIRBench](https://arxiv.org/abs/2511.14758)

**Dense embeddings, top tier**

- Nemotron-3 Embed (NVIDIA, open weights, 32k context). RTEB(beta) public / private average [V, leaderboard export of 30 November 2026 mixed with NVIDIA's own runs]: Nemotron-8B 74.57 / 86.13; voyage-4-large 73.15 / 84.85; Nemotron-1B 68.60 / 81.50; Octen-Embedding-8B 75.36 / 81.57; Qwen3-8B 69.37 / 78.38; Qwen3-4B 67.07 / 77.11; Qwen3-0.6B 61.04 / 71.17 — [Nemotron 3.5 paper](https://arxiv.org/abs/2612.02850)
- Same paper, MMTEB retrieval | LongEmbed at 32k tokens [V]: Nemotron-8B 75.45 | 88.53; Octen-8B 71.61 | 78.00; Nemotron-1B 71.04 | 85.04; Qwen3-8B 70.88 | 80.12; Qwen3-4B 69.60 | 80.93; Qwen3-0.6B 64.65 | 74.05; EmbeddingGemma-300M 62.49 | 75.92. Training data includes MIRACL and MLDR, so those two sets are not clean tests for it — [Nemotron 3.5 paper](https://arxiv.org/abs/2612.02850)
- Older RTEB snapshot from a third-party mirror (imported 6 May 2026, before Nemotron 3), average | legal subset: voyage-4-large 79.70 | 71.5; Octen-8B 79.38 | 79.38; voyage-4 77.94 | 70.1; gemini-embedding-001 75.85 | 69.28; voyage-4-lite 75.07 | 67.61; Cohere embed-v4 72.99 | 67.29; Qwen3-8B 72.43 | 70.34; text-embedding-3-large 65.45 | 57.3; voyage-law-2 64.26 | 64.26; text-embedding-3-small 59.24 | 52.14; bge-m3 56.39 | 50.94. Not comparable with the NVIDIA export above — [benchmarklist RTEB mirror](https://benchmarklist.com/benchmarks/rteb/)
- Partial independent check of Nemotron-1B on whole corpora with one RTX 5090: MIRACL Chinese 0.649 over 4.93M passages against 0.662 on the reduced corpus; Japanese 0.741 against 0.744. The published Chinese figure (0.642) was not reproduced (0.663) — [NVIDIA forum post by a user](https://forums.developer.nvidia.com/t/nemotron-retrieval-on-one-rtx-5090-4-9m-passage-miracl-zh-7-0m-ja-and-where-embedding-and-reranking-nims-top-out/387528)
- Giga-Embeddings-instruct-3B-0826 (Sber, Russian focus) [V]: MTEB Russian 74.57, English 71.93, multilingual 63.9; the 10B mixture-of-experts version 74.99 / 72.23 / 65.60 — [model card](https://huggingface.co/ai-sage/Giga-Embeddings-instruct-3B-0826)

**Dense embeddings, 0.2–0.7B, same test protocol.** LightOn's comparison [V for LightOn's own models], MIRACL 18 languages (hard-negative version) | MLDR long documents, 13 languages | BEIR English — [LightOn blog](https://huggingface.co/blog/lightonai/mdenseon-mlateon)

| Model | MIRACL | MLDR | BEIR |
|---|---|---|---|
| BGE-M3 dense | 69.62 | 52.47 | 48.78 |
| pplx-embed-v1-0.6b | 68.20 | 43.98 | 56.70 |
| jina-embeddings-v5-text-small | 66.56 | 43.83 | 56.70 |
| Arctic-Embed-L v2 | 66.53 | 48.03 | 55.55 |
| jina-embeddings-v5-text-nano | 65.84 | 47.20 | 56.08 |
| EmbeddingGemma-300M | 64.58 | 40.89 | 53.69 |
| gte-multilingual-base | 64.14 | 56.65 | 51.08 |
| harrier-oss-v1-0.6b | 63.68 | 44.23 | 55.04 |
| Qwen3-Embedding-0.6B | 60.62 | 50.06 | 55.33 |
| granite-311m-multilingual-r2 | 59.74 | 41.86 | 49.24 |
| voyage-4-nano | 58.65 | 51.97 | 49.96 |
| mDenseOn | 58.02 | 51.59 | 56.70 |

- Independent ranking of 55 open models up to about 1B parameters over 551 small tasks in 40+ languages (HAKARI-Bench, June 2026, [I]), dense macro average: jina-v5-text-small 64.93, jina-v5-nano 63.80, harrier-0.6b 63.68, pplx-0.6b 63.64, EmbeddingGemma 62.58. BGE-M3 is only 10th overall but first on short multilingual questions (NanoMIRACL). **BM25 is first on both long-document series** (NanoMLDR and NanoLongEmbed, documents of 5K–326K characters), because many dense models cut the document off; the best dense model there is Qwen3-Embedding-0.6B — [HAKARI-Bench](https://arxiv.org/abs/2606.22778)
- harrier-oss-v1 on MTEB v2 [V]: 270M 66.5, 0.6B 69.0, 27B 74.3 — [model card](https://huggingface.co/microsoft/harrier-oss-v1-0.6b)
- Granite multilingual R2 on MIRACL Russian [V]: 311M 56.86, 97M 51.30 — [Granite paper](https://arxiv.org/abs/2605.13521)

**Late interaction (ColBERT family)**, same LightOn protocol, MIRACL | MLDR | BEIR [V]: mLateOn (307M) 67.04 | **77.92** | 57.56; pplx-embed-v1-late-0.6b 69.55 | 55.51 | 56.11; jina-colbert-v2 65.65 | 11.54 | 52.96; LFM2.5-ColBERT-350M 42.45 | 61.05 | 54.50; GTE-ModernColBERT 36.35 | 45.95 | 54.23 — [LightOn blog](https://huggingface.co/blog/lightonai/mdenseon-mlateon)

- For mLateOn: the MLDR training split was used for seven languages; Russian was not among its retrieval training languages. On MIRACL languages it never trained on it scored 67.59 against 57.42 for its dense twin [V] — [LightOn blog](https://huggingface.co/blog/lightonai/mdenseon-mlateon)
- Independent, English only: on NanoBEIR-en the top two of 44 systems are late interaction (ColBERT-Zero 67.97, GTE-ModernColBERT 67.47) against 66.97 for the best dense model, 64.05 for SPLADE-v3 and 57.15 for BM25; these English models "sink low" on multilingual tasks — [HAKARI-Bench](https://arxiv.org/abs/2606.22778)

**Learned sparse**

- Same-protocol table [V, LightOn], BEIR | MIRACL | MLDR: MILCO-300M 53.33 | 70.05 | 51.78; mSlideOn 56.00 | 62.78 | 61.68; gte-multilingual-base sparse 40.27 | 57.49 | 70.75; BGE-M3 sparse 40.20 | 55.48 | 62.13; OpenSearch multilingual-v1 (no neural query encoder) 48.26 | 59.41 | 27.52 — [mSlideOn card](https://huggingface.co/lightonai/mSlideOn)
- OpenSearch neural-sparse-encoding-multilingual-v1 (160M, query side = tokenizer plus weight table, 15 languages) [V]: MIRACL average 0.629 against 0.305 for BM25; **Russian 0.658 against 0.256**; pruned version 0.655 on Russian with about 75 terms per document — [model card](https://huggingface.co/opensearch-project/opensearch-neural-sparse-encoding-multilingual-v1)
- MILCO (560M) [V]: +34.1% over BGE-M3 sparse and +3.58% over Qwen3-Embedding-8B on MIRACL — [MILCO paper](https://arxiv.org/abs/2510.00671). The independent table above confirms it beats Qwen3-0.6B on Russian (0.461 against 0.431) but not that it beats Qwen3-8B (0.526) — [NeuCLIRBench](https://arxiv.org/abs/2511.14758)
- shimmer-multilingual (December 2026, 26 MB, no transformer, no query encoding, "drop-in replacement for BM25") [V], shimmer | BM25 with stemming | dense static model of the same family: full MIRACL 39.41 | 23.64 | 29.37; MMTEB retrieval 51.91 | 44.16 | 48.78; RTEB(beta) 38.63 | 36.80 | 27.62. The card says these MIRACL values correct an earlier evaluation error, so older figures in the project README differ — [model card](https://huggingface.co/minishlab/shimmer-multilingual)

**Rerankers**

- HAKARI-Bench [I], reranking a fixed BM25 + dense top 100: only Qwen3-Reranker-0.6B (68.03) beats the best dense model scored on the same candidates (65.51). bge-reranker-v2-m3 63.07, gte-multilingual-reranker-base 62.97. On short non-English questions bge-reranker-v2-m3 leads (67.41, best dense 65.9) — [HAKARI-Bench](https://arxiv.org/abs/2606.22778)
- MIRACL, reranking Qwen3-Embedding-0.6B candidates [V, Querit authors], average | Russian: no reranker 59.87 | 58.90; Qwen3-Reranker-0.6B 59.59 | 59.36; jina-reranker-v3 66.83 | 67.35; Qwen3-Reranker-4B 67.47 | 68.90; bge-reranker-v2-m3 67.64 | 68.06; Querit-A0.4B 67.70 | 71.69; Qwen3-Reranker-8B 68.97 | 69.78; Querit-4B 71.13 | 74.47 — [Querit paper](https://arxiv.org/abs/2606.19037)
- Contradiction to note: Qwen3-Reranker-0.6B is first in HAKARI-Bench, gives nothing on MIRACL in the Querit paper, and harms a strong ranking in NeuCLIRBench. bge-reranker-v2-m3 may have seen MIRACL-like training data, which HAKARI's authors warn about — [HAKARI-Bench](https://arxiv.org/abs/2606.22778), [Querit paper](https://arxiv.org/abs/2606.19037), [NeuCLIRBench](https://arxiv.org/abs/2511.14758)
- Voyage rerank-3 (30 September 2026) [V, relayed by OpenRouter]: 2.14% above Cohere Rerank 4 Pro and 3.31% above Qwen3-Reranker-8B over 93 datasets — [OpenRouter listing](https://openrouter.ai/voyageai/rerank-3)
- Cohere's current generation is Rerank 5 (Pro and Fast), 32k context, multilingual; Rerank 4 is "previous generation" — [Cohere models page](https://docs.cohere.com/docs/models)
- Nemotron-3.5-Rerank 1B / 8B [V]: +1.8 and +2.1 nDCG points in agentic retrieval tests — [Nemotron 3.5 paper](https://arxiv.org/abs/2612.02850)

**Sizes and licences** (licence field and parameter count read from the Hugging Face model pages)

| Model | Parameters | Licence | Commercial use |
|---|---|---|---|
| [Qwen3-Embedding-0.6B](https://huggingface.co/Qwen/Qwen3-Embedding-0.6B) / [8B](https://huggingface.co/Qwen/Qwen3-Embedding-8B) | 0.60B / 7.57B | Apache-2.0 | yes |
| [Octen-Embedding-8B](https://huggingface.co/Octen/Octen-Embedding-8B) | 7.57B | Apache-2.0 | yes |
| [Nemotron-3-Embed-1B](https://huggingface.co/nvidia/Nemotron-3-Embed-1B-BF16) / [8B](https://huggingface.co/nvidia/Nemotron-3-Embed-8B-BF16) | 1.14B / 7.95B | OpenMDW-1.1 | yes, per [NVIDIA paper](https://arxiv.org/abs/2612.02850) |
| [Giga-Embeddings 3B](https://huggingface.co/ai-sage/Giga-Embeddings-instruct-3B-0826) / [480M](https://huggingface.co/ai-sage/Giga-Embeddings-instruct-480M-0826) | 3B / 0.48B | MIT | yes |
| [harrier-oss-v1-0.6b](https://huggingface.co/microsoft/harrier-oss-v1-0.6b) | 0.60B | MIT | yes |
| [pplx-embed-v1-0.6b](https://huggingface.co/perplexity-ai/pplx-embed-v1-0.6b) / [late](https://huggingface.co/perplexity-ai/pplx-embed-v1-late-0.6b) | 0.60B | MIT | yes |
| [BGE-M3](https://huggingface.co/BAAI/bge-m3) | about 0.57B | MIT | yes |
| [voyage-4-nano](https://huggingface.co/voyageai/voyage-4-nano) | 0.35B | Apache-2.0 | yes |
| [granite-311m-multilingual-r2](https://huggingface.co/ibm-granite/granite-embedding-311m-multilingual-r2) | 0.31B | Apache-2.0 | yes |
| [EmbeddingGemma-300M](https://huggingface.co/google/embeddinggemma-300m) | 0.30B | Gemma terms | with conditions |
| [jina-embeddings-v5-text-small](https://huggingface.co/jinaai/jina-embeddings-v5-text-small) / [nano](https://huggingface.co/jinaai/jina-embeddings-v5-text-nano) | 0.60B / 0.21B | CC-BY-NC-4.0 | no, without a paid licence |
| [mLateOn](https://huggingface.co/lightonai/mLateOn), [mDenseOn](https://huggingface.co/lightonai/mDenseOn), [mSlideOn](https://huggingface.co/lightonai/mSlideOn) | 0.31B, 0.31B, 0.34B | Apache-2.0 | yes |
| [jina-colbert-v2](https://huggingface.co/jinaai/jina-colbert-v2) | 0.56B | CC-BY-NC-4.0 | no |
| [shimmer-multilingual](https://huggingface.co/minishlab/shimmer-multilingual), [blink-multilingual-64M](https://huggingface.co/minishlab/blink-multilingual-64M) | static | MIT | yes |
| [bge-reranker-v2-m3](https://huggingface.co/BAAI/bge-reranker-v2-m3) | 0.57B | Apache-2.0 | yes |
| [Qwen3-Reranker-0.6B](https://huggingface.co/Qwen/Qwen3-Reranker-0.6B) / [4B](https://huggingface.co/Qwen/Qwen3-Reranker-4B) | 0.60B / 4.02B | Apache-2.0 | yes |
| [zerank-2](https://huggingface.co/zeroentropy/zerank-2) | 4.02B | Apache-2.0 | yes |
| [Nemotron-3.5-Rerank-1B](https://huggingface.co/nvidia/Nemotron-3.5-Rerank-1B-BF16) | 1.55B | OpenMDW-1.1 | same licence as above |
| [jina-reranker-v3.5](https://huggingface.co/jinaai/jina-reranker-v3.5) | 0.60B | CC-BY-NC-4.0 | no, without a paid licence |

Voyage (except nano), OpenAI, Google and Cohere models are reached through their APIs; no open weights for them were seen.

**Local evidence, Russian legal codes (27 December 2026).** 50 plain-language questions, right article in top 1 / top 3 / top 8: words only 6 / 8 / 15; Giga-3B dense 34 / 45 / 49; hybrid with word weight 0.1: 32 / 45 / 48 — local file `/Users/meoyawn/Developer/rulaw/README.md`

### Inferences

- For Russian prose on a 16 GB Mac, a 3–4B dense model at 8-bit is the largest class that fits comfortably. The already used Giga-3B is in this class, and the local test supports it. Nothing found shows a same-size model beating it on Russian.
- If a smaller model is needed, the candidates with permissive licences are Nemotron-3-Embed-1B, BGE-M3, pplx-embed-v1-0.6b, voyage-4-nano and Giga-480M. BGE-M3 is strong for short questions over short passages, but old and weak on broad tests.
- mLateOn is the most interesting new component for long prose, but the evidence is vendor-only and partly trained on the same benchmark.
- Learned sparse without a query encoder looks like a cheap upgrade for the word channel on short fragments. Claims are self-reported, and the one independent Russian test found BGE-M3's sparse output worse than BM25.

### Gaps

- No Russian legal retrieval benchmark other than the project's own 50 questions was found. The RTEB legal subset is not Russian as far as could be seen.
- Giga-Embeddings has no independent test; all its scores come from Sber.
- No independent benchmark of Voyage rerank-3 or Cohere Rerank 5 was found. Nemotron 3 has only the forum check above.
- Independent multilingual tests of mLateOn, mSlideOn, shimmer or OpenSearch multilingual were not found.
- The Hugging Face page for Querit-Reranker-4B did not open without sign-in; its licence is unknown.

## 2. What each stage adds over BM25

### Takeaway

The two stages with consistently large gains are a strong dense model and, when it is big enough and gets at least 50 candidates, a reranker. Fusion helps when words and vectors are about equally good and can hurt when one dominates. LLM-written chunk context is a weak buy: later independent tests found small or no gains, while cutting at document structure and prepending the title path is cheaper and did better.

### Cited Findings

**Whole pipelines compared on one dataset**

T2-RAGBench (April 2026, [I], 23,088 questions over 7,318 financial documents) — [paper](https://arxiv.org/abs/2604.01733)

| Method | Recall@5 | nDCG@10 |
|---|---|---|
| BM25 | 0.644 | 0.515 |
| Dense, text-embedding-3-large | 0.587 | 0.466 |
| Dense with HyDE (GPT-4.1-mini) | 0.544 | 0.433 |
| Multi-query with RRF | 0.640 | 0.506 |
| Dense with LLM chunk context | 0.615 | 0.490 |
| Hybrid RRF | 0.695 | 0.551 |
| Hybrid with LLM chunk context | 0.717 | 0.571 |
| Hybrid, then Cohere Rerank 4 Pro on 50 | **0.816** | **0.683** |

BGE-M3 authors' own figures (2024, [V]), average / Russian — [BGE-M3 paper](https://arxiv.org/abs/2402.03216)

| Method | MIRACL (short passages) | MLDR (long documents) |
|---|---|---|
| BM25 | 31.9 / 25.6 | 53.6 / 61.3 |
| Dense | 69.2 / 70.1 | 52.5 / 59.5 |
| Learned sparse | 53.9 / 44.5 | 62.2 / 72.9 |
| Late interaction | 70.5 / 71.2 | 57.6 / 64.2 |
| Dense + sparse | 70.4 / 69.8 | 64.8 / 75.6 |
| All three | 71.5 / 71.7 | 65.0 / 73.8 |

- Language processing matters for BM25: with language-specific analysers its average rises from 31.9 to 38.5 on MIRACL and from 53.6 to 64.1 on MLDR, above dense on long documents — [BGE-M3 paper](https://arxiv.org/abs/2402.03216). A common Python BM25 library scored 0.01–0.20 worse than Anserini's — [Fusion Tax](https://arxiv.org/abs/2610.30612)

**Hybrid fusion**

- For: +0.036 nDCG over BM25 on financial documents (above) — [T2-RAGBench](https://arxiv.org/abs/2604.01733). Fusing three strong neural systems gave Russian 0.564 against 0.526 for the best single one — [NeuCLIRBench](https://arxiv.org/abs/2511.14758)
- Mixed: on seven BEIR sets (October 2026, [I]) weighted mixing with 0.6–0.7 weight on dense beat dense alone on average everywhere (SciFact 0.720 to 0.731, FiQA 0.385 to 0.409, NFCorpus 0.337 to 0.355), but 8–21% of questions got worse than dense alone. RRF beat dense only where both sides were about equally good — [Fusion Tax](https://arxiv.org/abs/2610.30612)
- Against: on reasoning-heavy BRIGHT (April 2026), adding BM25 lifted a weak dense model from 13.7 to 17.2 but added noise to strong ones — [paper](https://arxiv.org/abs/2604.03676). The local legal test also shows no gain from fusion (32 / 45 / 48 against 34 / 45 / 49) — local `README.md`

**Reranking**

- For: +0.13 nDCG over hybrid on financial documents — [T2-RAGBench](https://arxiv.org/abs/2604.01733). On full corpora a 1B reranker over the top 100 added +0.034 (MIRACL Chinese), +0.030 (Japanese) and +0.064 (HotpotQA); a 500M one gave 37–60% of that — [forum benchmark](https://forums.developer.nvidia.com/t/nemotron-retrieval-on-one-rtx-5090-4-9m-passage-miracl-zh-7-0m-ja-and-where-embedding-and-reranking-nims-top-out/387528)
- Against: bge-reranker-v2-m3 over 30 candidates helped on three of seven BEIR sets (TREC-COVID +0.142, FiQA +0.042, SciFact +0.019), did almost nothing on two and hurt two (ArguAna −0.116, SciDocs −0.007) — [Fusion Tax](https://arxiv.org/abs/2610.30612). On Russian news 0.6B rerankers lowered a strong ranking from 0.564 to 0.51, while 4B and 8B raised it to 0.580 and 0.597 — [NeuCLIRBench](https://arxiv.org/abs/2511.14758)
- Depth: Recall@5 was 0.458 with 20 candidates, 0.826 with 50 and 0.888 with 100. The 20-candidate value is below the unreranked hybrid (0.695), which the authors attribute to missing documents; treat it with caution — [T2-RAGBench](https://arxiv.org/abs/2604.01733)
- After reranking, adding BM25 to dense candidates changed nDCG by at most 0.011 on six of seven sets — [Fusion Tax](https://arxiv.org/abs/2610.30612)

**Contextual chunk headers**

- Vendor claim (September 2024, [V]): top-20 retrieval failures fell from 5.7% to 3.7% with contextual embeddings (−35%), to 2.9% with contextual BM25 (−49%) and to 1.9% with reranking (−67%); cost $1.02 per million document tokens — [Anthropic](https://www.anthropic.com/research/contextual-retrieval)
- Independent, positive but modest: Recall@5 +0.028 on dense and +0.022 on hybrid — [T2-RAGBench](https://arxiv.org/abs/2604.01733)
- Independent, no clear gain (August 2026, eight chunking methods, up to 1M documents). Recall@100 on KILT-1M for plain | title-prefixed | LLM context: Gemma 94.68 | 94.95 | 94.30; Qwen 94.03 | 94.28 | 93.93; Snowflake 92.87 | 93.13 | 93.25. LLM context cost $9.60–14.73 for 10K documents — [chunking study](https://arxiv.org/abs/2608.16586)
- Independent, controlled with shuffled headings as a placebo (October 2026). Coverage nDCG@10, Wikipedia | scientific papers: fixed windows 0.362 | 0.098; fixed windows + LLM context 0.391 | 0.114; cut at structure, no prefix 0.403 | 0.117; **cut at structure + real title path 0.413 | 0.125**; shuffled title path 0.403 | 0.109. A reranker added 0.04–0.06 to nearly every variant. English, bge-large embedder — [placebo study](https://arxiv.org/abs/2610.10170)
- The same study found that choosing sections first and fragments second hurts (−0.033 | −0.015) — [placebo study](https://arxiv.org/abs/2610.10170)
- Small 2025 test (20% of NFCorpus): plain 0.291, LLM context 0.295, context + BM25 + reranker 0.308, late chunking 0.294 — [Merola and Singh](https://arxiv.org/abs/2504.19754)

**Document expansion (questions written per passage)**

- BM25 mean over five BEIR sets (October 2025, authors' own): no expansion about 0.347; Doc2Query about 0.360; simple LLM questions about 0.357; Doc2Query++ about 0.369 (+6.5%). On ArguAna simple LLM questions hurt (0.3437 to 0.3304) — [Doc2Query++](https://arxiv.org/abs/2510.09557) (means derived)
- For dense search (Contriever, a weak 2021 model) a separate index of questions raised the mean from about 0.359 to about 0.399; appending questions to the text before embedding was worse than keeping them separate — [Doc2Query++](https://arxiv.org/abs/2510.09557)

**Query rewriting and HyDE**

- Best current study (December 2026, [I], 13 methods, 22 LLM set-ups, 25 English collections, BM25 only). Mean nDCG@10 over nine collections, gain over BM25 (0.4148): ADORE +0.118, ThinkQE +0.109, LameR +0.094, CSQE +0.085, MuGI +0.079, Query2doc +0.064, HyDE +0.056, keyword methods +0.013 to +0.034, ReFormeR −0.003 — [Sadeghi and Lin](https://cs.uwaterloo.ca/~jimmylin/publications/Sadeghi_Lin_SIGIR-AP2026b.pdf)
- With a 0.5B LLM, 62.8% of method–collection pairs did not beat BM25, and the mean fell below it (0.4249 against 0.4365). Going from 32B to 72B added nothing. API cost with GPT-5.4-mini at low effort: $0.022 per query for ThinkQE, $0.048 for ADORE — [Sadeghi and Lin](https://cs.uwaterloo.ca/~jimmylin/publications/Sadeghi_Lin_SIGIR-AP2026b.pdf)
- Against, for dense search: HyDE lowered nDCG from 0.466 to 0.433 — [T2-RAGBench](https://arxiv.org/abs/2604.01733). Across 11 techniques, 12 datasets and 24 retrievers (2023–2024), expansion helped weak retrievers and generally harmed strong ones — [Weller et al.](https://arxiv.org/abs/2309.08541)
- For, over learned sparse (September 2026, [I]): all 12 comparisons with SPLADE-v3 were positive, best relative gains +4.8% to +9.5%, robust when the original query keeps at least 30% of the weight — [SPLADE-v3 expansion](https://arxiv.org/abs/2609.37911)

### Inferences

Rough value order for a local Russian prose tool. This is a judgement across different datasets, not one measured experiment.

| Stage | Typical gain | One-time cost | Cost per query | Verdict |
|---|---|---|---|---|
| Strong dense model (3B+) | large on plain-language questions | hours on a Mac, minutes on a GPU | one short encoding | take |
| Cut at structure + title path | +0.01 to +0.05 | none | none | take |
| Reranker of 4B+, or a hosted one, on 50–100 candidates | +0.03 to +0.13 | none | seconds locally, under 1 s hosted | optional, test first |
| Fusion with BM25 | −0.01 to +0.04 | seconds | milliseconds | keep words for exact terms and article numbers, with low weight |
| Rewriting by a strong LLM | up to +0.12 on BM25; often negative on dense | none | LLM call | only if BM25 is the main channel |
| Questions per passage | about +0.02 on BM25 | LLM pass over the corpus | none | second choice |
| LLM chunk context | 0 to +0.03 | about $25–31 at Anthropic's quoted rate (derived) | none | skip at first |

- When the caller is itself an LLM agent, it already rewrites queries, so a built-in HyDE step probably adds little. This was not measured.

### Gaps

- No independent test of these stages on Russian legal or long Russian prose was found, apart from the news table and the local test.
- No test of LLM-written questions with a modern 3–8B embedder was found; published gains use weak dense models.
- Two fetched papers were not studied in detail and are not used: [HyDE with feedback](https://arxiv.org/abs/2511.19349) and [query rewriting biases](https://arxiv.org/abs/2604.06097).

## 3. Small and fast models: quality lost, speed gained, throughput

### Takeaway

Going from 8B to 0.6B costs about 6–8 points on broad benchmarks and about 0.10 nDCG on Russian news, for roughly 6 times the speed; 0.3B encoders are 13–22 times faster than 8B. Static embeddings lose about 15–17 points against 0.3–0.6B models and are best seen as a better BM25, not a replacement for a dense model.

### Cited Findings

**Quality lost**

- 8B to 4B to 0.6B, Qwen3: MMTEB retrieval 70.88 / 69.60 / 64.65; RTEB private 78.38 / 77.11 / 71.17 — [Nemotron 3.5 paper](https://arxiv.org/abs/2612.02850). Russian news nDCG@20: 0.526 / 0.519 / 0.431 [I] — [NeuCLIRBench](https://arxiv.org/abs/2511.14758)
- 8B to 1B, Nemotron [V]: MMTEB retrieval 75.45 to 71.04; long documents 88.53 to 85.04 — [Nemotron 3.5 paper](https://arxiv.org/abs/2612.02850)
- One user's own test with paraphrased English questions (112 questions, M4 Mac), right posting in the top 5: Qwen3-4B Q4 71%, bge-large 45%, bge-small 32% — [HF forum](https://discuss.huggingface.co/t/best-local-embedding-model-for-job-posting-search-on-a-16-gb-m4-mac/183201)
- Static models, MMTEB retrieval [V]: blink-multilingual-64M 47.52, potion-multilingual-128M 41.22 — [model2vec results](https://raw.githubusercontent.com/MinishLab/model2vec/main/results/README.md). For comparison, Qwen3-0.6B 64.65 and EmbeddingGemma 62.49 on MMTEB retrieval; task lists may differ — [Nemotron 3.5 paper](https://arxiv.org/abs/2612.02850)
- On full MIRACL the dense static model scores 29.37, and the sparse static one 39.41, against BM25 23.64 [V] — [shimmer card](https://huggingface.co/minishlab/shimmer-multilingual)
- Lower precision costs almost nothing. Giga-3B GGUF, nDCG@10 on RuBQ + SciFact: full .7788, 8-bit .7784, 4-bit .7783 (third party) — [GGUF card](https://huggingface.co/ai-babai/giga-embeddings-0826-3b-gguf). 8-bit vectors lose under 0.02 points; binary vectors lose 1.9–2.6 points, or 0.1–0.3 after rescoring the top 50 [V] — [Nemotron 3.5 paper](https://arxiv.org/abs/2612.02850)

**Throughput on an H100**, 512-token inputs, largest batch ([I], August 2026) — [The Embedder's Dilemma, table 18](https://arxiv.org/abs/2608.12875)

| Model | Tokens/s | Times faster than Qwen3-8B |
|---|---|---|
| multilingual-e5-base (278M) | 1,910,005 | 65 |
| BGE-M3 (568M) | 640,425 | 22 |
| EmbeddingGemma (308M) | 374,988 | 13 |
| jina-v5-nano | 327,790 | 11 |
| Qwen3-0.6B | 175,692 | 6 |
| Qwen3-4B | 46,080 | 1.6 |
| Qwen3-8B | 29,262 | 1 |

- Different source, vLLM with batch 16 on an H100 [V]: Giga-3B 87.9–91.5k tokens/s, Giga-10B MoE 102–115k, Qwen3-4B 70.1k, Nemotron-8B 42.6k. Qwen3-4B differs by 1.5 times from the table above, so treat all figures as ±50% — [Giga card](https://huggingface.co/ai-sage/Giga-Embeddings-instruct-3B-0826)

**Throughput on consumer and small cards**

- RTX 5090, Nemotron-3-Embed-1B at fp16: 272 passages/s (MIRACL-length); the older 300M model 2,138 passages/s; a 1B reranker 983 pairs/s — [forum benchmark](https://forums.developer.nvidia.com/t/nemotron-retrieval-on-one-rtx-5090-4-9m-passage-miracl-zh-7-0m-ja-and-where-embedding-and-reranking-nims-top-out/387528)
- RTX PRO 4500, Giga-3B 8-bit through llama.cpp: 10,031–11,185 tokens/s, about eight times slower than vLLM on an H100 — [GGUF card](https://huggingface.co/ai-babai/giga-embeddings-0826-3b-gguf)
- bge-m3, 512-token texts/s [GPU-rental vendor]: A5000 about 190, A6000 about 265, H100 about 1,240. vLLM is 2.6–2.9 times faster than TEI for Qwen3 models; on a 4090 the two are near parity for the 8B model — [RunPod benchmark](https://www.runpod.io/blog/gpu-embedding-workloads-benchmark)

**Throughput on Apple Silicon**

| Machine | Model | Speed | Source |
|---|---|---|---|
| M1 Pro 16 GB | Giga-3B Q8, llama.cpp | about 2.9 fragments/s (24,328 fragments in about 2 h 20 min) | local `README.md` |
| M4 Pro 48 GB | Giga-3B Q8, Metal | 788–834 tokens/s | [GGUF card](https://huggingface.co/ai-babai/giga-embeddings-0826-3b-gguf) |
| M4 Pro 48 GB | Giga-3B Q4, Metal | 732–799 tokens/s | same |
| M4 16 GB | Qwen3-0.6B | about 19 chunks/s | [HF forum](https://discuss.huggingface.co/t/best-local-embedding-model-for-job-posting-search-on-a-16-gb-m4-mac/183201) |
| M4 16 GB | Qwen3-4B Q4 | 3.3 chunks/s | same |
| M4 16 GB | bge-large / bge-small (English) | 34 / 366 chunks/s | same |
| M2 Max 32 GB | Qwen3-0.6B / 4B / 8B, MLX | 44K / 18K / 11K tokens/s [V] | [mlx repo](https://github.com/jakedahn/qwen3-embeddings-mlx) |
| M5, GPU | bge-reranker-v2-m3 | 19 pairs/s, about 1.6 s for 30 candidates | [Fusion Tax](https://arxiv.org/abs/2610.30612) |
| M5, CPU | bge-small / bge-large | 40 / 5 abstracts/s | same |

- Not credible: a blog claiming 4,800 bge-m3 passages/s at 512 tokens on an M5 Max, which would be about four times the H100 figure above — [Contra Collective](https://contracollective.com/blog/local-embeddings-apple-silicon-nomic-bge-qwen3-m5-max-2026)
- Memory: Giga-3B Q8 is a 3.35 GB file using 5.04 GB on Metal; Q4_K_M is 1.96 GB using 3.65 GB. Q4 is not faster than Q8 — [GGUF card](https://huggingface.co/ai-babai/giga-embeddings-0826-3b-gguf). Locally, search used about 3.7 GB and took about 1 s including model load — local `README.md`

### Inferences

- On an M1 Pro, 150,000 fragments with Giga-3B Q8 at the locally measured speed take about 14.4 hours (derived, assuming similar fragment length; local fragments average about 850 characters). One night plus a morning, or minutes on a rented GPU.
- The mlx figure for Qwen3-4B (18K tokens/s on an M2 Max) is over 20 times the M4 Pro llama.cpp figure for a 3B model. It probably reflects very different batching or measurement; do not plan on it.
- Local 4-bit weights save memory, not time.
- On an M4, a 0.6B model indexes about 6 times faster than a 4B one (19 against 3.3 chunks/s), but the Russian test above suggests it gives up most of the advantage over BM25.

### Gaps

- No published embedding throughput for an M1 Pro was found; only the local measurement exists.
- No trustworthy RTX 4090 figure was found. RunPod's page mentions the card without its number in the readable text. Another site lists 7,200–9,800 tokens/s without a method and was not used.
- No speed test of static or inference-free sparse models on an M1 Pro was found; "hundreds of thousands of documents per second" is the vendor's phrase — [shimmer card](https://huggingface.co/minishlab/shimmer-multilingual)

## 4. Price and time to embed 25–30 million tokens

### Takeaway

Money is not the constraint: every route costs under $7, several are free or under $1, and most finish in under an hour. The choice should rest on Russian quality and on whether the query encoder can run locally, because an API-only model needs the network for every search.

### Cited Findings

Costs and times are derived from the cited prices and limits. "Time at the limit" assumes the account reaches its token limit.

| Provider and model | Price per 1M tokens | 25–30M tokens | Limit | Time at the limit |
|---|---|---|---|---|
| Voyage voyage-4-large | $0.12 | **$0** (first 200M free), else $3.00–3.60 | 3M tokens/min, 2,000 requests/min (tier 1) | 8–10 min |
| Voyage voyage-context-4 | $0.12 | same | 3M tokens/min | 8–10 min |
| Voyage voyage-4 | $0.06 | $0, else $1.50–1.80 | 8M tokens/min | 3–4 min |
| Voyage voyage-4-lite | $0.02 | $0, else $0.50–0.60 | 16M tokens/min | about 2 min |
| OpenAI text-embedding-3-large | $0.13 | $3.25–3.90 | 1M tokens/min (Build), 5M (Launch) | 25–30 min / 5–6 min |
| OpenAI text-embedding-3-small | $0.02 | $0.50–0.60 | not checked | – |
| Google gemini-embedding-001 | $0.15, batch $0.075 | $3.75–4.50, batch $1.88–2.25 | batch queue 500K tokens (tier 1), 5M (tier 2) | not obtained |
| Google gemini-embedding-2 | $0.20, batch $0.10 | $5.00–6.00, batch $2.50–3.00 | same | not obtained |
| Cohere embed-v4 | $0.12 (third-party source) | $3.00–3.60 | 2,000 inputs/min | about 75 min |
| Jina v5-text-small | $0.05 (third-party source) | $1.25–1.50 | 2M tokens/min (paid) | 13–15 min |
| Alibaba qwen3.7-text-embedding | $0.07 | $1.75–2.10 | 1M tokens/min, 2,000 requests/min | 25–30 min |
| Alibaba text-embedding-v4 | $0.07 | $1.75–2.10 | 1M tokens/min, 1,800 requests/min | 25–30 min |
| DeepInfra Nemotron-3-Embed-8B | $0.035 | $0.88–1.05 | 200 parallel requests | not stated |
| DeepInfra Nemotron-3-Embed-1B | $0.015 | $0.38–0.45 | same | not stated |
| DeepInfra bge-m3 | $0.01 | $0.25–0.30 | same | not stated |

Sources:

- Voyage — [prices](https://docs.voyageai.com/docs/pricing), [limits](https://docs.voyageai.com/docs/rate-limits), [batch](https://docs.voyageai.com/docs/batch-inference). Batch is 33% cheaper with a 12-hour window, but the free credit does not apply to it.
- OpenAI — [prices](https://developers.openai.com/api/docs/pricing), [3-large limits](https://developers.openai.com/api/docs/models/text-embedding-3-large). No batch price for embeddings was seen on these pages.
- Google — [prices](https://ai.google.dev/gemini-api/docs/pricing), [limits](https://ai.google.dev/gemini-api/docs/rate-limits). On the free tier, content is used to improve Google's products.
- Cohere — the official [pricing page](https://cohere.com/pricing) showed no per-token price for Embed 4 in the readable text; the figure is from [Puter](https://developer.puter.com/tutorials/cohere-api-pricing/). [Limits](https://docs.cohere.com/docs/rate-limits) are official.
- Jina — [official page](https://jina.ai/embeddings/) gives limits and 10M free tokens (non-commercial) but no per-token price; the price is from [Bifrost's calculator](https://www.getmaxim.ai/bifrost/llm-cost-calculator/model/jina-embeddings-v5-text-small).
- Alibaba — [prices](https://www.alibabacloud.com/help/en/model-studio/model-pricing) (international region, first 1M tokens free), [limits](https://www.alibabacloud.com/help/en/model-studio/rate-limit).
- DeepInfra — [prices](https://deepinfra.com/pricing).

**Hosted rerankers**

- Voyage rerank-3 $0.05 and rerank-3-lite $0.02 per 1M tokens, first 200M tokens free — [Voyage prices](https://docs.voyageai.com/docs/pricing)
- Cohere Rerank 4 Pro $2.50 and Fast $2.00 per 1,000 searches (third-party source) — [Puter](https://developer.puter.com/tutorials/cohere-api-pricing/). One search is one query with up to 100 documents; documents over 500 tokens are split and counted separately — [Cohere](https://cohere.com/pricing)
- Alibaba qwen3-rerank $0.10 per 1M tokens — [Alibaba prices](https://www.alibabacloud.com/help/en/model-studio/model-pricing)

**Rented GPU**

- RunPod per hour: A5000 $0.27, RTX 3090 $0.50, RTX 4090 $0.89, L40S $1.09, RTX 5090 $1.39, A100 $2.09, H100 PCIe $2.89, H100 SXM $4.39 — [RunPod prices](https://www.runpod.io/pricing)
- Lambda per hour: A100 40 GB $1.99, H100 SXM $4.59–4.79 — [Lambda prices](https://lambda.ai/pricing)

Pure compute time for 25–30M tokens, derived from the throughput figures in section 3:

| Set-up | Time | Compute cost |
|---|---|---|
| H100, Qwen3-8B | 14–17 min | $0.70–0.85 |
| H100, Qwen3-4B | 9–11 min | $0.45–0.55 |
| H100, Giga-3B (vLLM) | about 5–6 min | about $0.25–0.30 |
| H100, Qwen3-0.6B | 2.4–2.8 min | about $0.15 |
| H100, BGE-M3 | under 1 min | under $0.05 |
| A5000, BGE-M3 | 4–5 min | about $0.02 |
| RTX PRO 4500, Giga-3B Q8 (llama.cpp) | 40–50 min | price not checked |
| M4 Pro, Giga-3B Q8 | 9–11 h | electricity |
| M1 Pro, Giga-3B Q8 | about 14 h | electricity |

### Inferences

- In practice, renting costs $1–3, because starting the machine, loading the model and copying data take longer than the embedding itself.
- Giga-3B on a rented H100 gives vectors that the same open model can query locally. The rented run must use the same instruction text, pooling and normalisation. Mixing full-precision document vectors with 8-bit query vectors should be safe given the near-equal scores above, but needs a quick check on the 50 local questions.
- Vector storage for 150,000 fragments: 1,024 dimensions take 0.61 GB as 32-bit floats and 0.15 GB as 8-bit; 2,048 dimensions take 1.23 GB and 0.31 GB. Exact search is fine at this size; the cited M5 test searched 171,000 vectors in 3.9 ms — [Fusion Tax](https://arxiv.org/abs/2610.30612)
- Late interaction stores one vector per token. At 128 dimensions ([LightOn's English paper](https://arxiv.org/abs/2607.27178)) and one byte per value, 25–30M tokens need about 3.2–3.8 GB before compression, a poor fit for a 16 GB machine.
- Reranking 100 fragments of 200 tokens (20,000 tokens) with rerank-3 costs about $0.001 per query.

### Gaps

- Gemini per-minute limits are shown only inside AI Studio after sign-in, so they were not obtained.
- Official Cohere Embed 4, Cohere Rerank 5 and Jina per-token prices were not found.
- Vast.ai live prices do not appear in the page's static text.
- Whether each provider accepts accounts or payments from a given country was not checked.

## 5. Lazy approaches: embed or rerank only the lexical candidates

### Takeaway

Scoring only BM25 candidates with dense vectors can match full dense search at the very top of the list when words already work, but it cannot find what BM25 missed. On the local Russian legal questions BM25 misses most answers, so a purely lazy design is a poor fit there; a full one-time index is cheap enough to avoid it.

### Cited Findings

**For**

- Direct measurement (2023, MS MARCO, English, precomputed vectors, TAS-B model): scoring only BM25 candidates at about 8 ms per query gave nDCG 0.684 on TREC DL 2019 and 0.691 on DL 2020, against 0.715 and 0.713 for exhaustive dense search. RR@10 on the development set was 0.345 against 0.347 — [LADR](https://arxiv.org/abs/2307.16779)
- For one weaker dense model (ANCE) scoring BM25 candidates even beat its own full search (0.653 against 0.617) — [LADR](https://arxiv.org/abs/2307.16779)
- HAKARI-Bench: embedding models scored on fixed BM25 + dense candidates were 1.9 points higher on average than in full search. A relevant document was guaranteed among the candidates, so this overstates real use — [HAKARI-Bench](https://arxiv.org/abs/2606.22778)

**Against**

- Recall is capped by the word search. In the same LADR test Recall@1000 was 0.755 against 0.842 for exhaustive search (0.868 against 0.978 on the development set). Adding neighbours from a precomputed similarity graph recovered it (0.872, nDCG 0.738), but that graph needs all vectors in advance — [LADR](https://arxiv.org/abs/2307.16779)
- BM25 candidates plus ColBERTv2 reranking stayed clearly below learned-sparse candidates plus the same reranking on MS MARCO, even with many candidates; learned sparse needed only 20–50 (January 2026) — [multivector reranking paper](https://arxiv.org/abs/2601.05200)
- Local test: words alone put the right article in the top 8 for only 15 of 50 plain-language questions, against 49 for dense — local `README.md`

**Storage-only laziness (LEANN, 2025)**

- LEANN keeps a small graph, under 5% of the raw data, and recomputes embeddings during search. At 90% recall over 60M passages with the Contriever encoder, Natural Questions took 2.48 s per query on an RTX 4090 and 13.84 s on an M1 Ultra. Indexing still embeds everything once — [LEANN](https://arxiv.org/abs/2506.08276)

**Measured cost of scoring candidates at query time**

- bge-reranker-v2-m3 on an M5: 19 pairs/s, 1.6 s for 30 candidates — [Fusion Tax](https://arxiv.org/abs/2610.30612)
- 1B reranker on an RTX 5090: median 143 ms for 100 passages — [forum benchmark](https://forums.developer.nvidia.com/t/nemotron-retrieval-on-one-rtx-5090-4-9m-passage-miracl-zh-7-0m-ja-and-where-embedding-and-reranking-nims-top-out/387528)
- jina-reranker-v3.5: 100 documents in 247 ms through the API [V] — [Jina](https://jina.ai/reranker/)

### Inferences

- Embedding 50 candidates per query with Giga-3B on the M1 Pro would take about 17 s at 2.9 fragments/s; a 0.6B model at the M4's 19 chunks/s would take about 2.6 s (derived). Only the small model is tolerable, and it is the one with the weak Russian result.
- A sensible lazy variant is caching: search with words at once, embed the corpus in the background, starting with fragments that searches touch, and store every vector. This gives a usable tool on day one and the full index after a night. No published test of this design was found.
- With the index costing under $7 or one night, the saving from laziness is small. It matters only for a corpus that changes constantly or is far larger than 150,000 fragments.
- If the word channel must supply candidates, improve it first: Russian stemming or lemmas, then an inference-free sparse model such as OpenSearch multilingual or shimmer, tested on the 50 questions.

### Gaps

- No study was found that measures computing embeddings on the fly for BM25 candidates only, with both quality and total latency. LADR used precomputed vectors.
- No such measurement exists for Russian or for legal text.
- LEANN's Mac figures come from an M1 Ultra with 128 GB; nothing was found for a 16 GB machine.
