# Legal information retrieval, state of the art as of December 2026 (focus: finding the right statute article)

Reading guide
- Research date: 2026-12-27. Results are 2025–2026 unless a year is given.
- "[own calc]" marks a difference computed here from two numbers printed in the source.
- "VENDOR" marks a number produced or sponsored by a company selling the ranked model.
- Numbers from different papers are not comparable (different corpora, splits, cut-offs). Compare only within one row or one source.
- Most sources are arXiv preprints. Peer-review status was not checked one by one.
- Target setting: about 150,000 fragments, civil-law statutes, non-English, queried by a frontier-model assistant. Only two civil-law statute benchmarks found come near this size: the Polish one (82,508 articles, 159,434 chunks) and the German GPBam (113,362 provisions). STARD has 55,348 articles, COLIEE 725. The US Housing Statute QA pool is larger (1.8 million passages, 10,676 to 155,974 per state).

## 1. Which legal retrieval benchmarks exist and matter at the end of 2026, and what are the top results?

### Takeaway
For statute retrieval in civil-law systems, the useful benchmarks are STARD, bBSARD/BSARD, JuriFindIT, GreekBarRetrieval, the 2026 Polish exam benchmark, GPBam, SearchFireSafety and COLIEE Task 3. The best-known commercial leaderboard (MLEB) is English-only, vendor-built, and contains no "lay question to code article" task.

### Cited Findings

**A. Statute-article benchmarks (closest to the target)**

| Benchmark (year) | Language, queries, corpus | Best reported result | Weak baselines |
|---|---|---|---|
| Polish exam benchmark (Aug 2026) | 300 bar-entrance questions (264 usable), 82,508 articles / 1,133 acts | Hit@1 72.3% (LLM annotations + dense + LLM rerank); Hit@20 86.0% (no-LLM fusion) | BM25 Hit@1 61.7, dense mE5-large 52.3 |
| GreekBarRetrieval (Aug/Sep 2026) | 283 bar-exam cases in everyday language, 6,308 articles | nDCG@10 0.43 (10-round ReAct loop over BM25); Recall@100 0.77 (Gemini-001 dense) | BM25 nDCG@10 0.10, R@100 0.36 |
| STARD (2024, still in use) | 1,543 real lay questions (Chinese), 55,348 articles | R@10 0.8195, MRR@10 0.7367 (LegalMALR, Jan 2026) | BM25 R@10 0.3943 |
| JuriFindIT (EACL Findings 2026) | 895 expert-written questions (Italian), 23,458 articles | R@5 77.80, nDCG@5 75.53 (fine-tuned encoder + law graph) | BM25 R@5 43.02 |
| bBSARD (Dec 2024) | 222 test questions, French and Dutch, 22,417 articles | French nDCG@10 46.69 (fine-tuned FlauBERT); zero-shot best 45.96 (voyage-3) | BM25 21.54 |
| SearchFireSafety (2026) | 876 real expert QA pairs (Korean), 4,467 provisions / 131 statutes | R@10 54.70, nDCG@10 38.05 (BGE-M3 + citation-graph rerank); 58.37 R@10 after fine-tuning | BM25 R@10 23.39 |
| GPBam (Nov 2026) | 81 German public-law exam cases, 113,362 provisions | gold-norm R@50 23.92% (LLM names norms + headnote route + hybrid) | hybrid only 8.52% |
| COLIEE Task 3 (2026) | 82 bar-exam statements (Japanese), 725 Civil Code articles | F2 0.9446 (HUKB); end-to-end accuracy 0.9512 (NOWJ) | see section 3 |
| Housing Statute QA (2025) | 6,853 yes/no questions (US), 1,837,403 passages | R@10 68.79 (E5-mistral-7b + structured query expansion) | BM25 40.81 |

- Polish: all figures — [Cengiz 2026](https://arxiv.org/pdf/2608.30929)
- Greek: all figures — [Beta et al. 2026](https://arxiv.org/pdf/2608.18752)
- STARD baselines — [STARD paper](https://arxiv.org/html/2406.15313v1); top result — [LegalMALR](https://arxiv.org/pdf/2601.17692)
- JuriFindIT (figures are on the validation set) — [JuriFindIT](https://aclanthology.org/2026.findings-eacl.221.pdf)
- bBSARD — [bBSARD](https://arxiv.org/html/2412.07462v1). On the original BSARD test split, the JuriFindIT authors report R@100 88.4 for their fine-tuned encoder against 82.7 for the older DSR — [JuriFindIT](https://aclanthology.org/2026.findings-eacl.221.pdf)
- SearchFireSafety — [Chae et al. 2026](https://arxiv.org/pdf/2604.06173)
- GPBam. Its gold set is every norm cited in a model solution, so recall@10 has a ceiling near 19% — [GPBam](https://arxiv.org/pdf/2611.18981)
- COLIEE 2026 — [official Task 3 table](https://coliee.org/COLIEE2026/results/task3)
- Housing Statute QA and Bar Exam QA — [Zheng et al. 2025](https://arxiv.org/pdf/2505.03970). A Dec 2026 test shows Housing QA is still hard: voyage-4-large 26.87 nDCG@10, best system 29.58 with rerank-3 — [Saka 2026](https://arxiv.org/pdf/2612.11751)

**B. Other statute sets worth knowing**
- LexRAG (Chinese multi-turn lay consultations, 17,228 articles): best Recall@5 only 32.45; BM25 13.69 — [LexPath](https://arxiv.org/pdf/2605.30205)
- GerLayQA (2024): 21k German lay questions mapped to Civil Code (BGB) paragraphs. Best of the old models tested, text-embedding-ada-002, had Recall@10 of 0.226 — [Büttner & Habernal 2024](https://aclanthology.org/2024.eacl-long.122.pdf)
- Uzbek legal RAG (Aug 2026): 178 expert-annotated questions; top-5 accuracy 0.961 for gemini-embedding-001, 0.876 for arctic-embed-l-v2.0, 0.832 for mE5-large — [Danielyan et al.](https://arxiv.org/pdf/2608.29284). The paper scores with "in-batch evaluation", which may mean an easier candidate pool than the full corpus.
- KoBLEX (Korean multi-hop statute QA): best provision F1 58.63, exact match 34.51 — [Decompose-and-Refine](https://arxiv.org/pdf/2605.24454)
- CRAwLeR (Polish and Danish statutes, queries that need another article to be understood): with LLM-added context, BGE-M3 R@10 0.587 vs BM25 0.470 (Polish); 0.551 vs 0.392 (Danish) — [CRAwLeR](https://arxiv.org/pdf/2606.21676)

**C. Case-law, contract and mixed benchmarks (less relevant to the target)**
- MLEB (Oct 2025, VENDOR: authors work at Isaacus, which sells the top model): 10 English datasets. Launch nDCG@10: Kanon 2 86.03, Voyage 3 Large 85.71, Voyage 3.5 84.07, Qwen3-8B 82.96, Gemini 80.90, Voyage Law 2 79.63, OpenAI 3-large 78.91, BGE-M3 69.44. No BM25 row — [MLEB](https://arxiv.org/html/2510.19365v1)
- MLEB later grew to 12 datasets (adds Legal RAG Bench and ECHR). Best published single models: voyage-4-large 86.38 (10 sets), Kanon 2 81.86 (12 sets). Best system, December 2026: 89.32 (10 sets) and 87.18 (12 sets), using dense retrieval, rerank-3 on long excerpts and learned fusion — [Saka 2026](https://arxiv.org/pdf/2612.11751)
- Legal RAG Bench (Mar 2026, VENDOR, Isaacus): 100 questions over 4,876 passages of an Australian criminal charge book. Retrieval accuracy: Kanon 2 86%, Gemini Embedding 001 53%, OpenAI 3-large 52% — [Butler & Butler](https://arxiv.org/pdf/2603.01710)
- LegalBench-RAG (contracts, 2024): newest result found is StrucChunk, character-recall@8 48.18% against 23.59% for recursive chunking with the same embedder — [StrucChunk, 2026](https://arxiv.org/pdf/2610.26313)
- CLERC (US case law): BM25 Recall@1000 is 48.3, reproduced exactly by an outside team; fine-tuned LegalBERT-DPR 68.5 is the published reference; a 2026 method adding dated citation context to BM25 reaches 70.2 — [Liu et al. 2026](https://arxiv.org/pdf/2607.17142)
- COLIEE 2026 Task 1 (Canadian case law): NOWJ F1 0.4220, JNLP 0.4126 — [NOWJ 2026](https://arxiv.org/pdf/2607.16603)
- LaborBench (Stanford, 2026, US statutory surveys): statute-specific tool STARA 83% accuracy (92% after correcting errors in the reference answers), best generic RAG 66% in the table (abstract says 70%), Lexis+ AI 64%, Westlaw AI 58% — [Afane et al.](https://arxiv.org/pdf/2603.03300)

### Inferences
- Size and question style drive the scores more than the model does. The same Polish exam source gives almost perfect nDCG on a 3,654-provision pool, but only 61.7% Hit@1 for BM25 on 82,508 articles.
- COLIEE Task 3 is too small (725 articles) to say much about a 150,000-fragment corpus.
- No public benchmark measures the full target setting: lay questions, 100k+ fragments, inflected language, frontier model as searcher. An in-house test set would be needed to choose between methods.

### Gaps
- The live MLEB leaderboard (isaacus.com/mleb) loads by script and came back empty, so later entries may exist.
- No Russian-language statute-retrieval benchmark was found in one English and one Russian query. That is weak evidence of absence.
- GerDaLIR is a case-law (precedent) set, not a statute set. Its individual results were not extracted.

## 2. Lay-language questions in civil-law countries: how big are the gaps (as asked vs rewritten; BM25 vs dense vs hybrid)?

### Takeaway
On lay questions, dense retrieval usually beats BM25 by a wide margin, and rewriting into legal language helps BM25 most (roughly +4 to +24 points of recall) and dense models less (mostly -1 to +9 points; +12 F1 in one multi-hop test). On questions already phrased in statutory language, the pattern can reverse: BM25 wins and rewriting hurts. Simple BM25+dense fusion is unreliable.

### Cited Findings

**A. Rewriting versus the question as asked**

| Source, metric | Retriever | As asked | Rewritten | Change [own calc] |
|---|---|---|---|---|
| Greek, R@100 | BM25 | 0.36 | 0.60 (one rewrite), 0.67 (10-round loop) | +0.24, +0.31 |
| Greek, nDCG@10 | BM25 | 0.10 | 0.20 (one rewrite), 0.43 (10-round loop) | +0.10, +0.33 |
| Greek, R@100 | Qwen3-8B dense | 0.67 | 0.73 | +0.06 |
| Greek, nDCG@10 | Qwen3-8B dense | 0.28 | 0.33 | +0.05 |
| STARD, R@5 | BM25 | 37.54 | 41.42 plain rewrite; 44.98 Query2Doc; 45.63 HyDE; 47.57 legal-structure expansion | +3.9 to +10.0 |
| LexRAG, R@5 | BM25 | 13.69 | 18.15; 21.99; 19.33; 24.65 (same order) | +4.5 to +11.0 |
| StatuteRAG (professional questions), R@5 | BM25 | 72.34 | 71.79; 76.56; 79.12; 81.68 (same order) | -0.6 to +9.3 |
| KoBLEX, provision F1 | BM25 | 45.44 | 58.63 | +13.2 |
| KoBLEX, provision F1 | BGE dense | 46.46 | 58.20 | +11.7 |
| Housing Statute QA, R@10 | BM25 | 40.81 | 51.09 | +10.3 |
| Housing Statute QA, R@10 | E5-mistral-7b | 65.31 | 68.79 | +3.5 |
| Bar Exam QA, R@10 | BM25 | 5.03 | 11.31 | +6.3 |
| Bar Exam QA, R@10 | E5-mistral-7b | 15.25 | 14.03 | -1.2 |
| Polish exam, Hit@1 | BM25 | 61.7 | 50.4 | -11.3 |
| Polish exam, Hit@1 | mE5-large dense | 52.3 | 50.0 | -2.3 |

- Greek rows. Seven dense encoders gained 0.03–0.09 R@100, while all BM25 variants gained at least 0.20 — [Beta et al. 2026](https://arxiv.org/pdf/2608.18752)
- STARD, LexRAG, StatuteRAG rows. Rewriting was done by a small model (Qwen2.5-7B) — [LexPath](https://arxiv.org/pdf/2605.30205)
- KoBLEX rows. The question was first split into sub-questions. Without that split, rewriting alone gave F1 of only 46.74 — [Decompose-and-Refine](https://arxiv.org/pdf/2605.24454)
- Housing and Bar Exam rows. Plain paraphrasing did not help at all (BM25 5.03 to 5.03). Free chain-of-thought expansion hurt E5-large on Housing (50.58 to 43.76). Only a structured "issue plus rule" expansion helped consistently — [Zheng et al. 2025](https://arxiv.org/pdf/2505.03970)
- Polish rows. These questions quote the statute closely and always name the act — [Cengiz 2026](https://arxiv.org/pdf/2608.30929)
- German exam cases: rewriting a case into 3–5 legal concepts tripled gold-norm recall@50 against the raw case text — [GPBam](https://arxiv.org/pdf/2611.18981)

**B. Lay versus professional phrasing**
- Polish, best off-the-shelf encoders: about 50% nDCG@10 on real lay questions (Lemkin, 8,383 provisions) versus 96% on exam-derived questions (LQuAD-PL, 3,654 provisions). The authors warn that questions generated from the statutes themselves give over-optimistic results — [Smywiński-Pohl et al. 2025](https://www.iccs-meeting.org/archive/iccs2025/papers/159110250.pdf)
- In the same study, training on 2,471 real lay questions lifted the best model from 49.6% to 62.0% nDCG@10. Training on exam-style questions lifted it to only 51.3%, and nDCG@100 fell in every setup — [same source](https://www.iccs-meeting.org/archive/iccs2025/papers/159110250.pdf)
- STARD: an encoder trained on formal case descriptions reached R@100 0.328 on lay questions, versus 0.907 when trained on lay questions — [STARD](https://arxiv.org/html/2406.15313v1)

**C. BM25 versus dense versus simple fusion (RRF or score fusion), same source per row**

| Source, metric | BM25 | Dense | BM25 + dense |
|---|---|---|---|
| STARD (lay), R@5 | 37.54 | 47.47 (bge-m3) | 45.68 (worse than dense) |
| LexRAG (lay, multi-turn), R@5 | 13.69 | 23.60 | 20.51 (worse) |
| Korean fire safety, R@10 | 23.39 | 53.77 (bge-m3) | 49.77 (worse) |
| Greek, R@100 | 0.36 | 0.67 (Qwen3-8B) | 0.64 (worse) |
| StatuteRAG (professional), R@5 | 72.34 | 72.53 (bge-m3) | 77.84 (better) |
| COLIEE training split, R@5 | 73.85 | 73.39 (bge-m3) | 79.82 (better) |
| Polish exam, Hit@1 / Hit@10 | 61.7 / 76.1 | 52.3 / 71.6 | 61.7 / 80.3 (equal at 1, better at 10) |
| JuriFindIT, R@5 | 43.02 | 74.91 (Qwen3-8B, zero-shot) | not tested |
| bBSARD French, nDCG@10 | 21.54 | 45.96 (voyage-3, zero-shot) | not tested |
| Brazilian legal sets, average nDCG@10 | 0.350 | 0.407 (Qwen3-8B) | not tested |

- Sources by row: [LexPath](https://arxiv.org/pdf/2605.30205) (STARD, LexRAG, StatuteRAG, COLIEE), [Chae et al.](https://arxiv.org/pdf/2604.06173), [Beta et al.](https://arxiv.org/pdf/2608.18752), [Cengiz](https://arxiv.org/pdf/2608.30929), [JuriFindIT](https://aclanthology.org/2026.findings-eacl.221.pdf), [bBSARD](https://arxiv.org/html/2412.07462v1), [Pereira et al.](https://arxiv.org/pdf/2605.04005)
- Fusion after fine-tuning (2024, Belgian French): about 70% of fusion combinations were worse than one of their own members. Without fine-tuning, fusion helped: best R@10 0.407 vs BM25 0.367 — [Louis et al. 2024](https://arxiv.org/pdf/2409.01357)
- Word-form handling for BM25 gave little. Polish suffix stripping: 60.2 vs 61.7 Hit@1. Greek pre-processing variants and parameter tuning: +0.05 R@100 at most — [Cengiz](https://arxiv.org/pdf/2608.30929), [Beta et al.](https://arxiv.org/pdf/2608.18752)

### Inferences
- Fusion pattern across these rows: it helps when BM25 and dense are about equally strong (professional questions) and hurts when BM25 is far weaker (lay questions). If BM25 receives a query already rewritten into legal terms, its weakness mostly disappears, so fusion could become useful again. None of the sources tested that combination cleanly.
- A frontier-model assistant already writes its own search queries, so the user's raw wording need not reach the index. The "as asked" columns then describe the worst case.
- Rewriting should be an added query, not a replacement: the Polish result shows it can damage questions that already use statutory wording.

### Gaps
- No study was found that has lawyers rewrite the same lay questions by hand and compares retrieval. All "rewritten" figures use LLM rewriting.
- Most rewriting tests used small or mid-size models (Qwen2.5-7B, gpt-oss-120b, gemini-3.1-flash-lite, Qwen3-32B). No test with a top frontier model as rewriter was found.

## 3. What did the winning teams of COLIEE 2025 and 2026 statute retrieval actually use?

### Takeaway
2025 (JNLP, F2 0.8365): embedding pre-retrieval, fine-tuned LLM rerankers, then an ensemble of LLMs to pick the final articles. 2026 changed the rules to end-to-end accuracy: NOWJ won with plain dense top-20 plus attention-based reranking and a 235B LLM, although its returned article list was very imprecise (F2 0.2224). The best pure retriever in 2026 was HUKB (F2 0.9446), whose method could not be found.

### Cited Findings

**COLIEE 2025, Task 3 (official table)**

| Team / run | F2 | Precision | Recall |
|---|---|---|---|
| JNLP_RUN1 | 0.8365 | 0.8037 | 0.8744 |
| CAPTAIN.H2 | 0.8301 | 0.8333 | 0.8516 |
| INFA | 0.6917 | 0.7671 | 0.6826 |
| mpnetAIIRLab | 0.6674 | 0.3562 | 0.8858 |

- Table — [coliee.org 2025](https://coliee.org/COLIEE2025/results/task3)
- JNLP's method: three stages, namely embedding-based pre-retrieval, LoRA/QLoRA fine-tuning, and model ensembling — [JAIST announcement, team's own institution](https://www.jaist.ac.jp/english/whatsnew/awards/2025/08/20-1.html)
- The organisers describe the best system as: retrieve candidates, rerank with an LLM-based cross-encoder, select the final articles with several LLMs. It was almost perfect on questions with one relevant article and weak at finding all articles when several apply — [organisers' abstract via Crossref](https://api.crossref.org/works/10.1007%2FS12626-026-00199-9)
- Conflict: NOWJ's paper reports F2 0.7702 and third place for its run H2 — [NOWJ 2025](https://arxiv.org/html/2509.08025v1). The official page lists the same run at 0.0137, unofficial due to late submission — [coliee.org 2025](https://coliee.org/COLIEE2025/results/task3). Do not cite NOWJ 2025 as an official third place.

**COLIEE 2026, Task 3 (official table; the task now requires articles plus a yes/no answer)**

| Rank | Team / run | Accuracy | F2 | Precision | Recall |
|---|---|---|---|---|---|
| 1 | NOWJ_run1 | 0.9512 | 0.2224 | 0.0549 | 1.0000 |
| 2 | JNLP1 | 0.9024 | 0.7796 | 0.5151 | 1.0000 |
| 5 | codyrag | 0.8537 | 0.1848 | 0.0439 | 1.0000 |
| 6 | BengoR2E2 | 0.8293 | 0.9242 | 0.8364 | 0.9797 |
| 7 | HUKBmix | 0.8171 | 0.9446 | 0.9431 | 0.9553 |
| 14 | DU2 | 0.7927 | 0.3168 | 0.0874 | 0.9654 |

- Table — [coliee.org 2026](https://coliee.org/COLIEE2026/results/task3)
- Ranking rule: accuracy first, and an answer counts only if all relevant articles were returned. F2 only breaks ties — [evaluation page](https://coliee.org/COLIEE2026/evaluation)
- NOWJ's winning run: Qwen3-Embedding-8B, cosine top 20, QRHead reranking (uses the LLM's attention signals), then Qwen3-235B with a few-shot prompt. Its other two runs used no reranker and a different LLM (DeepSeek-R1) and scored 0.8902 — [NOWJ 2026](https://arxiv.org/pdf/2607.16603)
- Team DU used BM25 on character bigrams plus following cross-references between articles. BM25 ranked the correct article first for 75 of 83 gold instances with no training. Its more complex run (BM25 + TF-IDF + BGE-M3 fusion with voting) scored lowest of its three — [DU 2026](https://arxiv.org/pdf/2607.11400)
- After the contest, DU swapped only the answering model and went from 79.3% to 91.5% on the same retrieved articles — [DU 2026](https://arxiv.org/pdf/2607.11400)

### Inferences
- NOWJ credits reranking for its gain, but run 1 also used a different answering model from runs 2 and 3, so the reranker's share is not isolated. DU's swap test suggests the model may explain much of it.
- With 725 articles, returning 20 per question already gives recall 1.0. That will not carry over to 150,000 fragments.
- What does carry over: recall is the binding requirement, a strong LLM tolerates some irrelevant articles, and questions needing several articles remain the hard case.

### Gaps
- The full COLIEE 2025 overview (Springer, open access) returned HTTP 503 on every attempt; only its abstract was read.
- No papers were found for JNLP 2025, JNLP 2026, HUKB 2026 or Bengo 2026, so the best 2026 retrieval method by F2 is unknown here.

## 4. Do domain-specific legal embeddings beat general ones, by how much, and who ran the test?

### Takeaway
On the vendor's own English benchmark the best legal model leads the best general model by under 1 point, and a newer general model has since drawn level. Outside vendor tests, older or small legal encoders often lose to strong general models. Fine-tuning a good general model on real question–article pairs gives larger and better-supported gains. No independent re-test of Kanon 2 was found.

### Cited Findings

**Vendor-run**
- Kanon 2 vs best general model at launch: 86.03 vs 85.71 (Voyage 3 Large), +0.3. Versus OpenAI 3-large (78.91): +7.1 [own calc]. VENDOR: Isaacus built both the benchmark and the model — [MLEB](https://arxiv.org/html/2510.19365v1)
- Legal RAG Bench shows a far bigger gap (86% vs 52–53%), but with 100 questions, one Australian source, and VENDOR authorship disclosed in the paper — [Butler & Butler](https://arxiv.org/pdf/2603.01710)
- Voyage's claim that voyage-law-2 beats OpenAI 3-large by 6% on eight legal datasets is VENDOR-reported (seen only as a search excerpt) — [Vercel model page](https://vercel.com/ai-gateway/models/voyage-law-2)

**Run by a third party (not Isaacus or Voyage, but itself a legal-AI company, judicialmind.ai)**
- Re-measured, 10 datasets: voyage-law-2 79.67; general models voyage-4 85.35 and voyage-4-large 86.32. On 12 datasets: 72.77 vs 80.89. The older legal model loses to its general successor by 6.7 and 8.1 points [own calc] — [Saka 2026, Table A6](https://arxiv.org/pdf/2612.11751)
- The Kanon 2 numbers in that paper were copied from the MLEB results file, not re-measured: 86.03 vs 86.38 for voyage-4-large (10 sets), 81.86 vs 81.05 (12 sets) — [Saka 2026](https://arxiv.org/pdf/2612.11751)

**Academic tests on non-English statutes**
- STARD, R@5: legal models SAILER 26.58 and ChatLaw 14.70 vs general bge-m3 47.47 — [LexPath](https://arxiv.org/pdf/2605.30205)
- Italian: Italian-Legal-BERT after fine-tuning 62.98 R@5 vs 76.02 for a fine-tuned general model (arctic-embed-m-v2.0) — [JuriFindIT](https://aclanthology.org/2026.findings-eacl.221.pdf)
- Greek, R@100: Euler-Legal-V1 0.68, level with general Qwen3-8B 0.67 and below Gemini-001 0.77. On nDCG@10 it was 0.25 vs 0.28 and 0.39 — [Beta et al. 2026](https://arxiv.org/pdf/2608.18752)

**Fine-tuning a general model on legal data**
- Italian: R@5 63.77 to 76.02 (arctic-embed-m-v2.0, 305M parameters). An untuned 7.6B general model already reached 74.91 — [JuriFindIT](https://aclanthology.org/2026.findings-eacl.221.pdf)
- Uzbek: top-5 accuracy 0.876 to 0.916 after fine-tuning, still below the untuned commercial Gemini model at 0.961 — [Danielyan et al.](https://arxiv.org/pdf/2608.29284)
- Brazilian Portuguese: tuning on legal data helped case law (0.199 to 0.294 nDCG@10) but not normative texts (0.307 to 0.310) and slightly hurt a legislative set (0.450 to 0.426) — [Pereira et al. 2026](https://arxiv.org/pdf/2605.04005)

### Inferences
- For a non-English statute corpus, start with a strong recent multilingual general model and test it on own questions. The evidence does not support paying for an English-centred legal model on reputation.
- "Legal" training data is mostly case law. The Brazilian result suggests such training may not help on statutes.

### Gaps
- No test of Kanon 2 or voyage-law-2 on any non-English statute benchmark was found.
- One 2026 paper lists voyage-law-2 at 79.6 beside Kanon 2 at 81.9 — [GreenLeaf](https://arxiv.org/pdf/2608.24936). These appear to mix the 10- and 12-dataset versions of MLEB, so that table should not be used for a comparison.

## 5. Evidence by method, for and against

### Takeaway
LLM reranking has the most consistent support for getting the right article to the top. Agentic search works but costs far more, and with weak models it can lose to BM25. Learned sparse and late interaction have almost no recent evidence on statutes.

### Cited Findings

**LLM reranking**
- For: removing the LLM reranker cut Hit@1 from 72.3 to 44.7, the largest effect in the Polish study. It was a small model (gemini-3.1-flash-lite) ordering 40 articles in one call. The whole pipeline costs $0.0023 per question, with a median of 7.8 s — [Cengiz](https://arxiv.org/pdf/2608.30929)
- For: on STARD, replacing a 4B reranker with an LLM (Qwen-Max) on the same 60 candidates raised MRR@10 from 0.6305 to 0.7546 and R@10 from 0.7230 to 0.8101 — [LegalMALR, Table 8](https://arxiv.org/pdf/2601.17692)
- Against: the Polish advantage over a no-LLM fusion system was gone by rank 10 (83.7 vs 82.2, not significant) — [Cengiz](https://arxiv.org/pdf/2608.30929)

**Dedicated rerankers (cross-encoders)**
- For: jina-reranker on BM25 lifted STARD R@5 from 37.54 to 44.15; on bge-m3 only from 47.47 to 48.88 — [LexPath](https://arxiv.org/pdf/2605.30205)
- For: rerank-3 on BSARD raised nDCG@10 from 36.05 to 38.29, and to 39.75 when shown longer excerpts — [Saka 2026](https://arxiv.org/pdf/2612.11751)
- Against: on LegalBench-RAG a general Cohere reranker lowered recall@8 from 26.30% to 24.34% — [figures as cited in StrucChunk](https://arxiv.org/pdf/2610.26313)

**Agentic, multi-round search**
- For: the Greek ReAct loop over BM25 had the best nDCG@10 (0.43), significantly above one rewrite + dense (0.33), and not significantly different from plain Gemini embeddings (0.39) — [Beta et al.](https://arxiv.org/pdf/2608.18752)
- Cost: 10 rounds used 20 LLM calls and 617,900 tokens per question, about 240 times the LLM tokens of one rewrite + dense. One round gave nDCG@10 0.34; five rounds 0.41 — [same source](https://arxiv.org/pdf/2608.18752)
- Against: on STARD, generic iterative methods scored below or near plain BM25 (37.54 R@5): IRCoT 30.98, A-RAG 30.19, CRAG 39.05. The framework's other LLM steps used 7–8B models — [LexPath](https://arxiv.org/pdf/2605.30205)
- Against: LegalMALR's trained multi-agent rewriting added little on STARD once a strong LLM reranked: R@10 0.8101 to 0.8195, while MRR fell from 0.7546 to 0.7367. It helped more on 118 hard queries: R@10 0.6329 to 0.6841 — [LegalMALR, Table 8](https://arxiv.org/pdf/2601.17692)
- Agents tend to ignore dates. Search agents rarely add time limits to queries, and models apply the wrong version of an amended article — [LegalSearch-R1](https://arxiv.org/pdf/2605.25920)

**LLM names the article from memory, then the system looks it up**
- For: in GPBam, looking up norms named by an LLM gave recall@10 of 9.04%, against 3.50% for hybrid search and 5.33% with reranking. Combining both gave 9.61% — [GPBam](https://arxiv.org/pdf/2611.18981)
- Against: for less-known state law this route was weaker than hybrid search (3.26% vs 4.31%) — [GPBam](https://arxiv.org/pdf/2611.18981)
- Polish: with no retrieval, a small model named the right article for 47.0% of questions. Giving it the right act but random articles dropped that to 37.7% — [Cengiz](https://arxiv.org/pdf/2608.30929)

**Learned sparse (SPLADE) and late interaction (ColBERT)**
- Only one statute comparison was found, from 2024 (Belgian French, small models). Zero-shot R@10: BM25 0.367, dense 0.146, SPLADE 0.107, ColBERT 0.148. After fine-tuning: dense 0.558, SPLADE 0.434, ColBERT 0.432 — [Louis et al. 2024](https://arxiv.org/pdf/2409.01357)

**Structure of the law**
- Following citation links between articles raised Korean R@10 from 48.70 to 53.26 (Qwen3-0.6B) and from 53.77 to 54.70 (BGE-M3) — [Chae et al.](https://arxiv.org/pdf/2604.06173)
- Italian law graph on top of a fine-tuned encoder: R@5 76.02 to 77.80, but R@100 91.29 to 90.55 — [JuriFindIT](https://aclanthology.org/2026.findings-eacl.221.pdf)
- Splitting text at article boundaries accounted for 88% and 73% of the total gain on two Indian codes — [StrucChunk](https://arxiv.org/pdf/2610.26313)
- LLM-written summaries and questions helped as an extra signal (+9.4 Hit@1 inside the pipeline) but were worse than the statute text as a replacement (45.8 vs 61.7) — [Cengiz](https://arxiv.org/pdf/2608.30929)

### Inferences
- The simplest setup with support from several sources: a strong multilingual dense index, plus BM25 fed with legal-language queries, plus an LLM choosing among roughly 40–60 candidates. A frontier assistant can do both the rewriting and the choosing.
- Article numbers named by the model from memory are a cheap extra route, provided every one is checked against the current text.

### Gaps
- No benchmark was found that tests a 2026 frontier model as the search agent over a statute corpus with article-level recall.

## 6. What evidence contradicts the leading view?

### Takeaway
The leading view is "hybrid + reranker + query rewriting + legal embeddings". Each part has at least one credible counter-example, and several studies find that better retrieval scores barely change the final answer.

### Cited Findings
- **"Dense beats BM25 in law."** Not when questions quote the statute: Polish BM25 61.7 vs dense 52.3 Hit@1, although the dense model was an older one — [Cengiz](https://arxiv.org/pdf/2608.30929). BM25 also beat every neural model zero-shot at R@10 on Belgian French in 2024 — [Louis et al.](https://arxiv.org/pdf/2409.01357)
- **"Hybrid is always safer."** Fusion lowered results on STARD, LexRAG, Korean and Greek data (section 2C). A general, non-legal 2026 study found that BM25 fusion can harm already-strong dense retrievers, for example 23.3 to 21.3 nDCG@10; read as a search excerpt only — [arXiv 2604.03676](https://arxiv.org/pdf/2604.03676)
- **"Rewriting always helps."** It cost BM25 11.3 points of Hit@1 on Polish exam questions — [Cengiz](https://arxiv.org/pdf/2608.30929)
- **"Legal embeddings are better."** See section 4: the current lead is under 1 point, in English, on a vendor benchmark.
- **"Better ranking means better answers."**
  - Polish: a 20-point Hit@1 advantage gave no gain in citation accuracy (67.3% vs 70.3%, not significant) — [Cengiz](https://arxiv.org/pdf/2608.30929)
  - German: nearly threefold retrieval recall bought at most 4.1 of 100 essay points; perfect retrieval bought 2–6 — [GPBam](https://arxiv.org/pdf/2611.18981)
  - Chinese lay dialogues: Claude Sonnet 4.6 and GPT-5.5 scored lower with every retriever tested than with none (Claude 33.33 without, 29.09 with the best retriever). On professional questions retrieval helped Claude strongly (67.77 to 86.81) — [LexPath, Table 6](https://arxiv.org/pdf/2605.30205)
- **Counter-evidence to that counter-evidence.** Vendor study: switching embedders moved answer correctness by 17.5 points, more than switching LLMs — [Butler & Butler, VENDOR](https://arxiv.org/pdf/2603.01710). Uzbek: a weaker retriever cut overall answer quality from 0.803 to 0.724 with the same generator — [Danielyan et al.](https://arxiv.org/pdf/2608.29284)

### Inferences
- Whether an article reaches the model's context matters more than its exact rank. For an assistant that reads 10–50 fragments, optimise Recall@20–50 first and Hit@1 second.
- Weak or near-miss retrieval can be worse than none, so the assistant should be able to reject what it finds and search again.

### Gaps
- Known weaknesses in key sources:
  - The Polish benchmark had LLM annotations on 27% of all articles but 100% of the correct ones, which inflates the annotation-based systems. BM25, dense and plain fusion are unaffected.
  - The Polish study has a single author and ran each configuration once.
  - LegalMALR's Table 5 and Table 8 give different figures for what looks like the same Qwen3 baseline (R@10 0.7579 vs 0.7230).
  - LexPath's COLIEE figures use a split of the training data, not the official test.
- Search was limited to sources reachable without login. PDFs were read as extracted text, so figures shown only in charts were not used.
