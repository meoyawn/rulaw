# Retrieval for the Russian language and Russian law (state: 27 December 2026)

## 1. Russian retrieval benchmarks: current leaders, and BM25 versus dense and hybrid search

Labels used in all sections: **[vendor]** = figure published by the maker or seller of the thing measured. **[self-reported]** = one developer's own repository or model card, not independently repeated. **[snippet]** = seen only in a search result, page not read. **[older]** = before 2025. **[own calc]** = arithmetic on two cited numbers. Scores are nDCG@10 ×100 unless said otherwise. Numbers from different sources are not comparable with each other.

### Takeaway
On Russian question-to-paragraph benchmarks dense models beat BM25 by about 8-9 points of nDCG@10 on average and by 30-45 points on natural questions (RuBQ, MIRACL). BM25 still wins on long documents and on some small lexical sets, and its lead or lag depends heavily on document length. Among the Russian scores that could be checked, GigaEmbeddings, FRIDA, Qwen3-Embedding-8B and gemini-embedding-001 lead; no Russian retrieval scores were found for the newest closed models.

### Cited Findings

**RusBEIR (MSU, April 2025): 17 datasets, BM25 on lemmas**
- Setup: Elasticsearch BM25 with the language analyser switched off, pymorphy3 lemmas and NLTK stopwords. "Hybrid" in this paper means retriever plus cross-encoder, not score fusion. [RusBEIR](https://arxiv.org/html/2504.12879v1)
- Averages over the datasets [RusBEIR](https://arxiv.org/html/2504.12879v1):

| System | nDCG@10 | Recall@10 |
|---|---|---|
| BM25 (lemmas) | 52.16 | 60.78 |
| BM25 + bge-reranker | 59.87 | 64.75 |
| mE5-large | 60.12 | 70.03 |
| BGE-M3 | 61.13 | 70.37 |
| USER-BGE-M3 | 60.19 | n/a |
| ru-en-RoSBERTa | 56.50 | n/a |
| mE5-large + reranker | 65.71 | n/a |
| BGE-M3 + reranker | 65.85 | 73.27 |

- Per dataset, nDCG@10 [RusBEIR](https://arxiv.org/html/2504.12879v1):

| Dataset | BM25 | mE5-large | BGE-M3 | BGE-M3 + reranker |
|---|---|---|---|---|
| RuBQ | 37.33 | 74.11 | 71.26 | 76.00 |
| MIRACL-ru | 25.13 | 66.99 | 70.50 | 76.44 |
| Ria-News | 64.63 | 80.67 | 82.99 | 86.85 |
| SberQuAD | 68.19 | 67.11 | 68.26 | 68.21 |
| SciFact-ru | 65.60 | 63.49 | 62.42 | 69.64 |
| wikifacts, whole articles | 84.28 | 66.09 | 74.50 | 83.91 (BM25 + reranker 85.25) |
| wikifacts, paragraphs | 61.31 | 50.15 | 54.55 | 63.76 (BM25 + reranker 66.61) |

- Conflict inside the paper: the text says dense models beat BM25 by 15.9 points on average, but its own table gives 8-9 points. Use the table. [RusBEIR](https://arxiv.org/html/2504.12879v1)

**RusBEIR follow-up (November 2025): 27 datasets, effect of length and corpus size**
- Average nDCG@10: BM25 43.58; mE5-large 50.67; BGE-M3 50.99; USER-BGE-M3 49.90; FRIDA 51.33 (best single model). With the BGE reranker: BM25 50.66, mE5-large 55.63, BGE-M3 55.66, FRIDA 55.89 (best overall). [RusBEIR follow-up](https://arxiv.org/html/2511.05079v1)
- By length, on the enlarged corpus: whole articles BM25 74.95 vs best dense 66.02 (USER-BGE-M3), FRIDA 60.54; paragraphs BM25 44.57 vs FRIDA 41.34, and BM25 + reranker 51.13; six-sentence windows roughly equal (BM25 31.54, FRIDA 32.09); single sentences BM25 13.58 vs FRIDA 20.79. [RusBEIR follow-up](https://arxiv.org/html/2511.05079v1)
- Growing the corpus tenfold lowered every model: paragraphs BM25 61.31 → 44.57 and mE5-large 50.15 → 28.81; whole articles BM25 84.28 → 74.95. Dense lost more than BM25 on this set. [RusBEIR follow-up](https://arxiv.org/html/2511.05079v1)

**Current scores in the public MTEB results repository (read 27 December 2026)**
- nDCG@10, with Recall@10 in brackets [MTEB results](https://github.com/embeddings-benchmark/results):

| Model | RuBQ | RiaNews | MIRACL-ru (full) | MIRACL-ru hard negatives |
|---|---|---|---|---|
| Giga-Embeddings-instruct | 80.62 (92.5) | 88.02 (94.8) | 74.79 (82.4) | n/a |
| Qwen3-Embedding-8B | 76.31 (89.4) | n/a | n/a | 73.80 (83.0) |
| Qwen3-Embedding-4B | 73.65 (86.8) | n/a | n/a | 71.74 |
| FRIDA | 72.93 (82.5) | 86.63 (93.9) | 71.95 (78.4) | n/a |
| bge-m3 | 71.22 (84.0) | 82.99 (92.3) | 70.16 (79.2) | 70.32 (79.5) |
| USER2-base | 66.98 (83.0) | 79.44 (90.4) | 49.88 | n/a |
| Qwen3-Embedding-0.6B | 66.91 (79.8) | n/a | n/a | 61.02 |
| gemini-embedding-001 | n/a | n/a | n/a | 73.95 (83.2) |
| harrier-oss-27b | n/a | n/a | n/a | 70.86 (80.6) |
| OpenAI text-embedding-3-large | n/a | n/a | n/a | 54.91 (66.1) |
| bm25s baseline | 27.11 (37.3) | 55.80 (68.4) | 15.35 (18.8) | 25.75 (31.7) |

- MTEB's current BM25 code uses Russian stopwords and Snowball stemming for Russian. [MTEB bm25.py](https://github.com/embeddings-benchmark/mteb/blob/main/mteb/models/model_implementations/bm25.py)

**ruMTEB rankings**
- A November 2026 paper lists RuMTEB v1.1 as mean / retrieval / reranking: GigaEmbeddings 74.16 / 81.41 / 74.02; FRIDA 70.95 / 76.38 / 71.50; BERTA 69.39 / 73.79 / 69.72; ruBERT-mini-FRIDA 63.22 / 64.70 / 65.62. BM25 on subword tokens, with no stemming or lemmas, gets 46.45 on retrieval. [StaRSE](https://arxiv.org/html/2611.14236v1)
- Sber's own paper reported lower and differently ordered numbers a year earlier: mean 69.1, retrieval 74.28, against GritLM-7B 75.79, BGE-M3 74.79 and e5-mistral-7b 74.19 on retrieval. **[vendor]** So its lead in retrieval appears in the later table and in the MTEB repository, not in its own paper. [GigaEmbeddings](https://arxiv.org/pdf/2510.22369)
- CPU cost per sentence: GigaEmbeddings 773.6 ms, FRIDA 110.9 ms, BERTA 19.4 ms. [StaRSE](https://arxiv.org/html/2611.14236v1)
- FRIDA-Embeddings-V2-2B appeared on 28 November 2026 ([FRIDA repo](https://github.com/ai-forever/FRIDA)): MIT licence, dense plus token vectors, 4,096-token window. On its maker's own text set, dense scores 0.680 against Nemotron-3.5-Embed-8B 0.742; late interaction 0.751; dense top 30 re-scored by token vectors 0.742. **[vendor]** [Model card](https://huggingface.co/ai-forever/FRIDA-Embeddings-V2-2B)

**Long Russian documents (MLDR-ru: 10,000 documents, 200 queries)**
- BM25 rises with how much of each document is indexed: 28.34 at 128 tokens, 34.07 at 2,048, 68.12 at 4,096, 69.97 at 8,192. Dense models on the same set: USER-BGE-M3 58.53, USER2-base 54.17, KaLM-v1.5 53.75, e5-mistral-7b 52.40, jina-v3 49.67. BM25 fused with a static embedder gets 73.07. [StaRSE](https://arxiv.org/html/2611.14236v1)

**True score fusion on Russian**
- Results conflict. On general long documents fusion adds about 3 points to BM25 (69.97 → 73.07, [StaRSE](https://arxiv.org/html/2611.14236v1)). The legal results, for and against, are in section 2.

### Inferences
- Legal fragments of 170-200 tokens are nearer to the "paragraph" and "six-sentence window" cases than to the "whole article" case. There BM25 and dense were close on RusBEIR's enlarged corpus, so neither should be dropped without a test on the real fragments.
- The very low MTEB BM25 numbers understate a good lexical index: on RuBQ the lemmatised RusBEIR run got 37.33 against 27.11. The two runs differ in engine, tokenisation and possibly settings, so the gap cannot be credited to lemmatisation.
- BM25's weakness is concentrated in natural questions. An assistant that rewrites questions into legal vocabulary before searching should narrow it (see the question-type table in section 2). That is an expectation, not a measured result on Russian.

### Gaps
- No Russian retrieval scores were found for gemini-embedding-2, FRIDA-V2 (ruMTEB) or voyage-4-large. The files checked held only visual-document tasks or nothing.
- Which preprocessing the older bm25s results in MTEB used was not established.
- No Russian benchmark was found that compares BM25, dense and score fusion side by side across many datasets. RusBEIR tests retriever plus reranker only.
- The live leaderboard page was not used; scores come from the result files behind it.

## 2. Benchmarks and datasets on Russian law

### Takeaway
Public Russian-law retrieval tests now exist, but all are small, recent and mostly self-reported; none covers 150,000 fragments or municipal acts. Dense retrieval beats BM25 in most of them, chiefly on lay questions, while the value of fusion and reranking flips from test to test. No published comparison of a frontier model with and without retrieval on Russian law was found.

### Cited Findings

**RuLawRetrieval (P. Alekseev, September-October 2026): the largest retrieval test found on statutes [self-reported]**
- 3,786 articles of six acts (Labour Code 534, Civil 1,717, Housing 241, Administrative Offences 1,071, Family 171, Consumer Protection 52) cut into 13,809 chunks of up to 600 characters. Test set 728 questions, plus 174 re-annotated "golden" ones and 716 hard Labour Code ones. Questions are synthetic and the re-annotation was done by Claude agents, not lawyers. [Dataset card](https://huggingface.co/datasets/alekseevpavel04/ru-law-retrieval), [repo](https://github.com/alekseevpavel04/ru-law-retrieval)
- Test results, nDCG@10 (Recall@10) [Dataset card](https://huggingface.co/datasets/alekseevpavel04/ru-law-retrieval):

| Model | Test | Hard Labour Code |
|---|---|---|
| FRIDA | 0.878 (0.964) | 0.854 |
| multilingual-e5-large-instruct | 0.865 (0.968) | 0.858 |
| e5-small fine-tuned on Russian law | 0.859 (0.962) | n/a |
| multilingual-e5-large | 0.859 (0.959) | n/a |
| bge-m3 | 0.856 (0.957) | 0.839 |
| Qwen3-Embedding-0.6B | 0.843 | n/a |
| USER2-base | 0.825 | n/a |
| multilingual-e5-small | 0.802 (0.905) | n/a |
| BM25, Russian stemmer | 0.670 (0.776) | 0.480 |

- **Question style decides BM25's fate** [Dataset card](https://huggingface.co/datasets/alekseevpavel04/ru-law-retrieval):

| Question type | Share of question words found in the right article | BM25 | e5-large | FRIDA |
|---|---|---|---|---|
| Everyday wording | 0.28 | 0.265 | 0.717 | 0.764 |
| Short search query | 0.91 | 0.822 | 0.914 | 0.936 |
| Lawyer-style | 0.75 | 0.922 | 0.945 | 0.935 |

- **Against fusion:** equal-weight RRF (k=60) of BM25 and FRIDA fell from 0.878 to 0.792, a loss of 0.087 (interval 0.067 to 0.107). Tuning on the dev set drove the BM25 weight to zero. [Repo](https://github.com/alekseevpavel04/ru-law-retrieval)
- One vector per whole article, truncated at 512 tokens, loses to chunks scored by their best chunk: 0.757 vs 0.802 for e5-small. 16% of articles exceed 512 tokens. [Repo](https://github.com/alekseevpavel04/ru-law-retrieval)
- Fine-tuning e5-small took 19 minutes on an RTX 3070 and added 0.057 on test and 0.109 on the hard set, but cost it general quality (RuBQ 0.686 → 0.659). [Repo](https://github.com/alekseevpavel04/ru-law-retrieval)
- Labels are incomplete: 37 of 174 re-checked questions (21%) had another relevant article. Of the 30 worst misses, 19 were inside the right code and 12 of those were a neighbouring article in the same chapter. [Repo](https://github.com/alekseevpavel04/ru-law-retrieval)

**Labour Code, 534 articles, 710 chunks, 92 questions (October-November 2026) [self-reported]**

| Method | Recall@1 | Recall@5 | Recall@10 | MRR |
|---|---|---|---|---|
| Postgres full text, `ts_rank_cd` | 19.7 | 39.5 | 46.1 | 0.251 |
| True BM25 on the same Postgres `russian` (Snowball) lexemes | 46.1 | 77.6 | 82.9 | 0.551 |
| multilingual-e5-small | 69.1 | 80.3 | 88.8 | 0.696 |
| Weighted RRF (k=10, dense weight 3) | 71.1 | 84.9 | 88.8 | 0.727 |
| + bge reranker | 80.3 | 90.8 | 92.8 | 0.816 |

- Source of the table: [hybrid-rag](https://github.com/DelixeamI/hybrid-rag). The reranker raised median latency from 27 to 416 ms on a GPU. Unanswerable questions were refused 16 of 16 times with 0 false refusals in 76. [hybrid-rag](https://github.com/DelixeamI/hybrid-rag)
- On the held-out half (37 questions) dense alone got Recall@5 86.5%, tuned fusion 90.5%, and the earlier equal-weight fusion with `ts_rank_cd` only 64.9%. The author warns that one question moves Recall@1 by about 2.7 points. [Experiment report](https://github.com/DelixeamI/hybrid-rag/blob/main/reports/experiment_hybrid.md)

**Bankruptcy law 127-ФЗ, 494 articles, 40 questions (September 2026) [self-reported]**
- Top-1 / top-3 / MRR: BM25 with morphology 32% / 50% / 0.44; e5 40% / 65% / 0.54; weighted hybrid (α=0.7) 42% / 75% / 0.60. [rag-legal-eval](https://github.com/Lev-Ossadtchi/rag-legal-eval)

**Court documents: 468 documents, 700 questions (cups.online task; repository December 2026) [self-reported]**
- Recall@5: TF-IDF 0.339; TF-IDF on lemmas 0.391; BM25 on lemmas 0.457; dense bge-m3-russian-legal 0.393; RRF 0.497; cross-encoder reranking 0.593; blended 0.596. Here BM25 beats the legal-tuned dense model. [RAG_system_for_legal_search](https://github.com/ewg-sl/RAG_system_for_legal_search)
- Answers by Qwen2.5-7B were 0.95-1.00 faithful when the right text was in the top five and 0.4 when it was not; it abstained in only 0.4 of the cases without the right text. [RAG_system_for_legal_search](https://github.com/ewg-sl/RAG_system_for_legal_search)

**Court practice of the IP court: 858 acts plus Civil Code part 4, 30 questions (May 2026) [self-reported]**
- nDCG@5, labels by NotebookLM: OpenAI 3-large 0.809; USER2-base 0.773 (0.797 with jina-reranker-v3); Cohere v4 0.700 → 0.793 with jina; Yandex 0.630 → 0.755 with the BGE reranker. The mxbai reranker hurt. Most differences were not significant and BM25 was not tested. [Habr 1030706](https://habr.com/ru/articles/1030706/)

**218 court acts, 70 questions labelled by ten contributors (April 2026): a warning about small tests**
- The author ran five configurations and withheld the results: after correcting for multiple comparisons, 1 of 30 tests was significant, and that one was unfair by design. BM25 on lemmas trailed the leader by 0.08 nDCG@10. Two rerankers moved the score by thousandths; proving a 0.005 gain would need 5,000+ questions. [Делай RAG](https://blog.delay-rag.ru/comparative-rulegal-rag-fuckup/)
- One ruling gave 39 chunks on average, so the top ten chunks held only 5-6 distinct cases, and 3.7 when each chunk carried a case summary. [Делай RAG](https://blog.delay-rag.ru/comparative-rulegal-rag-fuckup/)

**Embedders fine-tuned on Russian law [self-reported]**
- bge-m3-russian-legal: 26,734 training pairs (court 14,046, federal 3,823, regional laws 8,865). Recall@1 / 5 / 10 on test 76.9 / 92.9 / 95.5. By type on validation: court 67.5 / 87.9 / 92.6; federal 85.1 / 96.7 / 97.4; **regional laws 75.6 / 96.9 / 98.8**. No baseline is given. This is the only regional-law retrieval figure found. [Model card](https://huggingface.co/Roflmax/bge-m3-russian-legal)
- FRIDA-V2-2B-Legal (LawIQ) gains little over its base: Recall@5 on Supreme Court plenum rulings 40.2 → 42.1 (older bge-m3-legal 30.3); on article-and-part questions 66.7 → 68.6 (56.4); on federal acts (4,951 questions, 43,399 documents) 50.6 → 51.8 (43.5). **[vendor]** The same card gives the base model only 11.2 on MIRACL-ru, which is out of line with about 72 for FRIDA v1 in MTEB, so its setup is doubtful. [Model card](https://huggingface.co/axsapronov/FRIDA-Embeddings-V2-2B-Legal)

**More evidence on fusion and reranking**
- Against: a bot over 2,064 summarised antimonopoly decisions got worse with any BM25 share, even 0.1. The measure was overlap of topic tags, not lawyer judgement. [Делай RAG, August 2026](https://blog.delay-rag.ru/delay_rag_few_moment_later/)
- Against reranking: on 401 contracts with 31 queries, BM25 + BGE-M3 RRF reached Recall@10 0.935; a reranker cut it to 0.806 as a replacement and 0.871 as a blend. [Habr 1082572](https://habr.com/ru/articles/1082572/)
- For metadata in the index: on a synthetic legal corpus, adding document name and date to the BM25 text raised exact citations from 16 to 36 of 36 and removed false citations (3 → 0 of 9). [psb-legal-rag](https://github.com/artemkasteam381-sketch/psb-legal-rag)
- More fragments can hurt: for contradictions in rulings, tuned embeddings plus a ranker raised recall from 72% to 90% on 30 documents, but extra fragments lowered overall accuracy. [RDL Journal, 2026](https://rdl-journal.ru/article/view/1177)

**Question answering benchmarks**
- LegalBench-RU (A. Kozlov, v0.3, June 2026): 846 tasks in 16 domains, written by an LLM and not reviewed by lawyers. Published results are closed-book only (section 4). The code has modes with supplied text, distractors and dated law, without published results. [Dataset](https://huggingface.co/datasets/AlsKozlov/legalbench-ru), [repo](https://github.com/AlsKozlov/legalbench-ru)
- A different LegalBench-RU is a 2025 HSE bachelor thesis on retrieval over Russian law. The page gives no size or scores. [HSE](https://www.hse.ru/en/edu/vkr/1047837596)
- "LegalBench-RAG Bilingual" is 5,018 machine-translated queries over US contracts, not Russian law. [Dataset](https://huggingface.co/datasets/ldasd/legalbench-rag-bilingual_v1_public)

**Nearest evidence on retrieval vs no retrieval (Kazakhstan law, partly in Russian, 2026)**
- 101,000 acts and rulings, about 77M tokens (38M in Russian), 104 lawyer-written questions. By expert judgement GPT-5.4 answered correctly 92 of 104 questions (88.5%) with e5-large retrieval and 81 (77.9%) with bge-m3, so the choice of retriever alone moved correctness by 11 questions. Retrieval F1 was 0.876 and 0.768. Similarity to reference answers (BERTScore) rose from 0.718 without retrieval to 0.842-0.887 with it, but experts' accuracy without retrieval was not found in the text. BM25 was not tested. [Computers 2026, 15(9), 556](https://www.mdpi.com/2073-431X/15/9/556)

**Corpus**
- RusLawOD: 308,056 federal texts, 198.8M tokens, last collected August 2026. It holds original texts rather than consolidated versions, and its page mentions no regional or municipal acts. [RusLawOD](https://huggingface.co/datasets/irlspbru/RusLawOD)

### Inferences
- The fusion conflict has a plausible pattern. It hurt with a strong dense model, mostly lay or synthetic questions and equal weights. It helped with weaker dense models, court texts or tuned weights. For a new corpus, fusion weights should be tuned, never assumed; equal-weight RRF is the risky default.
- Most tests have 30-100 questions, so differences under about 5-10 points in them are noise. RuLawRetrieval (728) and the court task (700) deserve the most weight.
- The Labour Code experiment shows the ranking formula can matter more than the choice between BM25 and vectors: same words, same index, Recall@5 39.5% vs 77.6%.
- Neighbouring articles of the right chapter are the typical miss. Letting the assistant open adjacent articles and the table of contents should recover many of them, though nobody measured this on Russian law.
- Accuracy will probably be lower at 150,000 fragments than in these 700-14,000-chunk tests, because RusBEIR models lost points when the corpus grew tenfold, and regional acts repeat federal wording.

### Gaps
- Not found: a Dialogue conference paper on legal retrieval; a legal retrieval task in MERA; any Russian-law retrieval test on municipal acts; any test near 150,000 fragments.
- Not found: any frontier model (GPT, Claude, Gemini) scored on Russian law with and without retrieval on the same questions.
- No test found scores retrieval of the correct edition by date on Russian law.

## 3. Published experience of legal assistants over Russian law

### Takeaway
The clearest architectural disclosure is Yandex's: it left one-shot RAG for a model that runs repeated searches as a tool, with separate checking of quotations and links. ConsultantPlus, Garant, Sber and Pravo.ru publish almost no quality figures, and the best third-party test puts all 31 services at or below 36 of 52 tasks solved.

### Cited Findings

**Yandex Нейроюрист [vendor]**
- December 2026 article: moved from one-shot RAG to model-driven search as a tool (the model writes queries, picks areas of law and source types, and repeats), then to a harness with sub-agents for legislation and court practice, verbatim quotes, automatic linking of act mentions, and grep plus semantic search over user files. [Yandex on Habr](https://habr.com/ru/companies/yandex/articles/1118054/)
- Reported gain of the new version over the one in production: overall +11.6%, correctness +18.2%, completeness +33.2%; preferred in 67.6% of paired comparisons. No absolute accuracy is given. [Yandex on Habr](https://habr.com/ru/companies/yandex/articles/1118054/)
- March 2026: search runs on YDB with several vector index types, and time fell from seconds to tenths of a second. [Код Дурова](https://kod.ru/yandex-neiroyurist-stal-tochnee)
- 86% of answers in internal tests (August-November 2025) were rated good by corporate lawyers. [platforms.su](https://platforms.su/project/2915)

**Third-party tests**
- Рунетлекс Бенчмарк: 31 services, 52 tasks, 28 experts, described as blind. Tasks solved and completeness: Cognevia 36 and 71%; Джейхелпер 35 and 68%; aiXpert 34 and 64%; Стриж 33 and 73%; Нейроюрист 31 and 63%; ГАРАНТ ИСКРА 25 and 64%; GPTLegal 25 and 60%; КонсультантПлюс ИИ-помощник 18 and 45%; the weakest 1 and 20%. General frontier models are not listed. [Results](https://benchmark.runetlex-academy.ru/), [method](https://benchmark.runetlex-academy.ru/method/)
- «Делай Bench» (December 2025): 11 lawyers ranked blind answers to 10 questions, 155 ratings, 5 = best. Mean: DeepSeek-R1 3.71, DeepSeek-V3 3.61, Нейроюрист third (above 3.4), Kenan models below 2.7. [Report](https://blog.delay-rag.ru/content/files/2026/07/-----------bench_legal-human-eval.pdf)
- In the same test, results split by topic. Where Нейроюрист has a knowledge base it scored 4.03, against 3.31 for DeepSeek-R1 and 2.93 for V3. Adding RAG to Kenan gave +0.55. Weighting by expert confidence cut the fluent DeepSeek-V3 from 3.61 to 3.27, meaning its errors were noticed by specialists only. [Report](https://blog.delay-rag.ru/content/files/2026/07/-----------bench_legal-human-eval.pdf)
- A blogger's November 2025 test gave GPT and Gemini 100% on a set where Нейроюрист got 63%; the method is not described. [Telegram «ИИ для юриста»](https://t.me/s/GPT_for_Lawyers?before=152)

**ConsultantPlus and Garant**
- ConsultantPlus launched a free check of chatbot answers in November 2026. It finds cited documents, checks that they exist and are in force, and flags likely inventions. It does not check conclusions. No accuracy is published. [ConsultantPlus](https://www.consultant.ru/about/presscenter/news/2026/11/article6310/)
- Garant ИСКРА 2.0 (October 2026) accepts up to 50,000 characters, asks clarifying questions (for example which procurement law applies) and offers extended analysis. No metrics. **[vendor]** [Garant](https://www.garant.ru/company/about/press/news/2264691/)

**Startup claims to treat with care**
- Карманный консультант claims 93% for itself against Claude Opus 5.5 65%, GPT-6 63% and GigaChat 3.5 Ultra 48%. **[vendor]** [pocket-consultant.ru](https://pocket-consultant.ru/lawyer/) The post it cites is from November 2025, tested older models on 25 cases and gives grades for three, so it does not support those percentages. [Klerk](https://www.klerk.ru/blogs/cfu/668525/) Рунетлекс gives the same service 30 of 52 and 65%. [Results](https://benchmark.runetlex-academy.ru/)

**Practitioners on architecture**
- A lawyer-developer's survey of 2026 papers (secondary source, foreign law) concludes that RAG has become one tool of an agent and still pays off for repeated questions over one corpus, versioning and speed. Cases it cites: on US federal rules with changed editions, a three-step search (AuthorityFirst-RAG) raised Recall@1 from 2.8% for BM25 with a date filter to 30.9%; a Turkish system with 35.8M fragments saw no gain from BGE-M3 over morphology-tuned BM25+; a programmatic quote check cut distorted quotes from 22% to 0. [Habr 1117466](https://habr.com/ru/articles/1117466/)
- An autumn 2026 article on agents over information-security rules proposes files plus grep for up to 1,000-2,000 pages with a strong model, a morphological index for misses or weak models, vectors for lay wording, and a tree for overview questions. These are stated hypotheses; the author has not run the full comparison. [Habr 1083156](https://habr.com/ru/articles/1083156/)
- The same article recommends one node per clause or article, the edition date in every node, the original text rather than a paraphrase, and a code check that each quote is found in the cited clause after normalising spaces, dashes and quotation marks. [Habr 1083156](https://habr.com/ru/articles/1083156/)
- In an English-language legal agent contest (2026), BM25 alone scored 0.269 and BM25 + semantic + RRF 0.468. Putting the whole 350,000-token corpus in context answered well (0.971) but cited poorly (0.563). [Habr 1014690](https://habr.com/ru/articles/1014690/)
- Finding the document is not enough: on technical documentation (not law), the right document was in the top ten for 96.3% of 188 questions, but only 84% of answers were right, and 19 reference answers proved wrong. [Habr 1106096](https://habr.com/ru/companies/psm_unlim/articles/1106096/)

**Ready connectors for agents**
- garant-mcp gives an agent search, verbatim article text, table of contents, list of editions, edition on a date and higher-court practice, through the user's own Garant subscription. [garant-mcp](https://github.com/semenboss95-design/garant-mcp)
- Law7 advertises a regional-law search tool, but its README says those tables are currently empty. [Law7](https://cdn.jsdelivr.net/gh/mikhashev/law7@main/README.md)

### Inferences
- The published direction (Yandex, practitioner surveys) matches the target setting: a strong model that searches several times, reads whole articles, and has its quotes and references checked by code.
- The gap between a service's own percentage and its result in a third-party test (93% vs 65%) suggests discounting vendor figures that lack a published method. The two metrics are not the same, so the size of the discount is unknown.

### Gaps
- Sber (GigaLegal): only announcements were seen, in search results. Pravo.ru / Caselook: nothing found on architecture or accuracy. ConsultantPlus and Garant publish neither.
- Рунетлекс: the method page read contained the task list but no visible scoring rule or funding statement, so possible interests are unknown.
- secrets.tbank.ru did not respond, and zakon.ru returned a protection page that was not bypassed.

## 4. What frontier models know of Russian law without search

### Takeaway
Without search, even the best models are unreliable on Russian federal law: in the one rubric-based test the leader got 52.7%, and models often answer from an outdated edition. Outright invention has become rarer in top models but has not disappeared. No measurement at all was found for regional or municipal acts.

### Cited Findings

**Closed-book scores**
- Property management, 123 real questions with expert rubrics, one run, LLM judge, called preliminary by its author (September-November 2026). "Incorrect" means the answer cites invented laws or facts [ru-prop-management-eval](https://github.com/toplenboren/ru-prop-management-eval):

| Model, no search | Score | Advice breaking the law (of 123) | Factually incorrect (of 123) |
|---|---|---|---|
| gpt-5.6-sol (no reasoning) | 52.7% | 2 | 7 |
| deepseek-v4.1-flash (no reasoning) | 49.1% | 7 | 13 |
| deepseek-v4-pro | 46.2% | 15 | 24 |
| GigaChat-3-Ultra | 44.9% | 20 | 20 |
| gpt-6-luna | 44.7% | 4 | 4 |
| claude-haiku-5.5 | 41.7% | 3 | 10 |
| GigaChat-2-Max | 26.5% | 35 | 57 |
| yandexgpt-5.1 | 21.6% | 28 | 30 |
| yandexgpt-lite | 18.0% | 39 | 54 |

- The author concludes that no model is ready for production without retrieval; reasoning adds only 2-3 points. [ru-prop-management-eval](https://github.com/toplenboren/ru-prop-management-eval)
- LegalBench-RU, closed book, knowledge / reasoning: YandexGPT 5.1 62 / 85; DeepSeek-v32 53 / 91; YandexGPT-5 Pro 52 / 83; Qwen3-235B 48 / 85; Qwen3.6 42 / 76; GPT-OSS-120B 21 / 76. Models reason far better than they recall. The authors also claim Russian models invent references to plenum rulings in 35-48% of cases. [LegalBench-RU](https://huggingface.co/datasets/AlsKozlov/legalbench-ru)
- Caveat: the tasks are LLM-written and await expert review; a separate paper calls these baselines preliminary. [TenetBench](https://arxiv.org/pdf/2610.29477)
- The two tests disagree on YandexGPT 5.1: first on knowledge in LegalBench-RU, near the bottom on property management. Task formats differ. [LegalBench-RU](https://huggingface.co/datasets/AlsKozlov/legalbench-ru), [ru-prop-management-eval](https://github.com/toplenboren/ru-prop-management-eval)

**Outdated wording**
- One question on extending driving licences, a rule amended at the end of 2023, was put to 16 models in June 2026. Five were right (Gemini 3.1 Pro Preview, Claude Opus 4.8, GPT-5.5, DeepSeek Pro and Flash). Six used the old edition (including Claude Sonnet 4.6, GPT-5.4 Nano, Gemini 3.1 Flash Lite and Grok Build 0.1). Four invented norms. One was unavailable. Models that erred recalled the amendment when hinted. [Лайкни](https://www.likeni.ru/analytics/neyroset-posovetovala-mne-srochno-pomenyat-prava-eto-byl-nevernyy-sovet/)

**Invented acts and misattributed positions**
- One legal question to 27 models (autumn 2026): several, including Xiaomi MiMo, MiniMax M3 and Mistral Large 4, invented federal law numbers and labelled them certain. Only a model with search cited the real July 2026 facts, and it still confused Civil Code articles 1274 and 1280. [Habr 1096934](https://habr.com/ru/articles/1096934/)
- A lawyer checked 62 AI references by hand: no invented court cases and one non-existent tax-service letter. The commoner fault was a real case without the position or quote attributed to it. Models also falsely said they had checked databases. This is an author's column, not a controlled test. [Garant, I. Pegov](https://www.garant.ru/ia/opinion/author/pegov-igor/2268063/)
- Courts now fine parties for fabricated citations. **[snippet]** [Прайм, 7 December 2026](https://1prime.ru/20261207/ii-875797207.html)

### Inferences
- Recall is the weak link and reasoning is not, which is the case where retrieval should help most. The size of that help on Russian law is unmeasured.
- Checking that a cited act exists is no longer sufficient. The check should also cover the edition date and whether the quoted text is in the cited clause.
- Knowledge of regional and municipal acts should be assumed to be close to nil until tested. The target project could measure it cheaply: 50-100 questions on Tatarstan and Kazan acts, asked with and without search.

### Gaps
- Two dedicated searches found no measurement for Tatarstan, Kazan or any other region or municipality.
- No closed-book rubric test of the largest current Claude or Gemini models on Russian law was found; ru-prop-management-eval covers Claude only through Haiku.
- The outdated-wording and invented-act tests use one question each, so they show that failures exist, not how often they occur.
- Percentages of 17-58% circulating on Russian blogs carry no source and were left out.

## 5. Lemmatisation versus Snowball stemming for Russian search

### Takeaway
Doing some morphology matters a great deal; which kind matters little. The only direct comparisons found are from 2006 and about 2009, and both put Snowball and dictionary or light methods within a few points of each other. No 2025-2026 head-to-head was found.

### Cited Findings
- **[older, 2006, includes a legal collection]** Gubin and Morozov (Kodeks consortium), TF-IDF engine, precision / recall [RCDL 2006](http://rcdl.ru/doc/2006/paper_67_v2.pdf):

| Method | Legal collection (all words) | Web collection (any word) | Mean words merged |
|---|---|---|---|
| None | 0.17 / 0.41 | 0.23 / 0.30 | n/a |
| Snowball | 0.22 / 0.64 | 0.24 / 0.41 | 9.77 |
| Stemka | 0.21 / 0.66 | 0.21 / 0.37 | 12.81 |
| AOT dictionary lemmatiser | 0.22 / 0.67 | 0.25 / 0.43 | 7.58 |
| Manual truncation | 0.18 / 0.57 | 0.17 / 0.35 | n/a |

- **[older, about 2009]** Dolamic and Savoy, Russian CLEF collection, mean average precision over six ranking models: none 0.0898; light stemmer 0.1710; aggressive 0.1684; Snowball 0.1650; 4-grams 0.1644. For BM25 alone: none 0.0881, light 0.1734, aggressive 0.1735, Snowball 0.1648, 4-grams 0.1710. Differences between stemmers were not significant; stemming against none always was. [Dolamic & Savoy](https://libra.unine.ch/server/api/core/bitstreams/2f6476c9-7779-4cbd-a6c7-6cde0c4e978e/content)
- Snowball fails on irregular forms: for детьми / детей average precision on that topic was 0.0227 against 0.6607 with the light stemmer. **[older]** [Dolamic & Savoy](https://libra.unine.ch/server/api/core/bitstreams/2f6476c9-7779-4cbd-a6c7-6cde0c4e978e/content)
- 2026, lemmas against no normalisation on court documents: TF-IDF Recall@5 0.339 → 0.391. [RAG_system_for_legal_search](https://github.com/ewg-sl/RAG_system_for_legal_search)
- 2026, checked in Postgres 17: the `russian` configuration merges оператор / оператора / операторам but not передавать and передача. «За рубеж» returned nothing where the statute says «трансграничная передача». SQLite FTS5 has no Russian stemmer. [Habr 1083156](https://habr.com/ru/articles/1083156/)
- Requiring all words to match (Postgres `plainto_tsquery`) finds almost nothing on colloquial questions. [hybrid-rag](https://github.com/DelixeamI/hybrid-rag)
- The ranking formula had a larger effect than any stemmer difference above: on identical Snowball lexemes, Recall@5 was 39.5% with `ts_rank_cd` and 77.6% with BM25. [hybrid-rag](https://github.com/DelixeamI/hybrid-rag)
- The RusBEIR authors chose lemmas, saying stemming suits Russian less well, but published no comparison. [RusBEIR](https://arxiv.org/html/2504.12879v1)
- Splitting into subword tokens without morphology also works for BM25: 52.46 with a ruBERT vocabulary against 42.18 with a list of the 150,000 commonest words, over 12 RusBEIR tasks. [StaRSE](https://arxiv.org/html/2611.14236v1)
- Engineering cost: Snowball adds about 0.2 MiB, pymorphy3 about 16 MiB. Changing either requires a full reindex. No quality was measured. [ReMe PR 781](https://github.com/agentscope-ai/ReMe/pull/781)

### Inferences
- Start with Snowball and real BM25, because it is available in Postgres and most engines; treat lemmatisation as a later, testable improvement. The evidence does not support expecting a large gain from it.
- Neither method bridges different roots or legal synonyms (рубеж / трансграничный, передавать / передача). That gap needs dense search or query rewriting by the model, not better morphology.
- An any-word query with BM25 ranking is a safer default than all-words matching when questions come from laypeople.

### Gaps
- No 2025-2026 study compares Snowball with pymorphy3 or another lemmatiser on the same Russian set with nDCG or Recall.
- The only comparison on Russian legal text is 20 years old, uses TF-IDF rather than BM25, and reports precision and recall only.
