# Structured and compiled knowledge bases versus plain chunk retrieval, as of December 2026 (focus: statutes)

## 1. GraphRAG, LightRAG, HippoRAG 2, RAPTOR and successors: what do independent evaluations show against BM25, dense and hybrid search, and what does indexing cost?

### Takeaway
At the target size, the only same-scale independent test (25.6M tokens, enterprise documents, not law) puts plain BM25 11 points ahead of the best LLM-built graph. Graphs do win on multi-hop encyclopedia questions, mostly with small models and a dense-only baseline. Building one for 25-30M tokens costs roughly $70-400 with a small model, so quality and upkeep are the obstacles, not price.

### Cited Findings

Labels: INDEPENDENT = not written by the authors of the graph method that is being judged. AUTHORS = the method's own builders. Numbers from different papers are not comparable with each other.

**Scale test, INDEPENDENT ("BM25 Wins at Scale", preprint v3, 31 July 2026)**
- Setup: 500 questions, 28 nested corpus sizes from 1.7M to 601M tokens, reader Qwen3.6-27B, embedder Qwen3-Embedding-0.6B, top-5 chunks of 1,200 tokens. [arXiv 2607.26497](https://arxiv.org/abs/2607.26497)
- Combined answer score by corpus size [arXiv 2607.26497](https://arxiv.org/abs/2607.26497):

| Corpus tokens | BM25 | File-system agent | HippoRAG 2 | Dense | LinearRAG | LightRAG | MS-GraphRAG |
|---|---|---|---|---|---|---|---|
| 1.7M | 74.7 | 77.4 | 66.2 | 58.1 | 46.2 | 48.0 | 45.9 |
| **25.6M (target size)** | **64.9** | **62.6** | **53.8** | **44.2** | **34.3** | not built | not built |
| 154.7M | 55.2 | 50.9 | 41.0 | 36.0 | 29.8 | not built | not built |
| 601M | 50.5 | 30.7 | not built | 29.9 | not built | not built | not built |

- Build cost measured: HippoRAG 2 used 724M LLM tokens for 154.7M corpus tokens (near-linear, exponent 1.01). MS-GraphRAG used 190M for 10.6M (0.92). LightRAG used 73M for 3.0M (1.36, super-linear, because it keeps rewriting merged entities). Single-instance speed: 11.9k, 1.8k and 0.8k LLM tokens per second. [arXiv 2607.26497](https://arxiv.org/abs/2607.26497)
- Giving an agent BM25 as its tool beat both alternatives (150 questions). At 1,144 documents: agent+BM25 90.1, file agent 87.1, one-shot BM25 81.3. At 511,959 documents: 69.4, 36.9 and 54.8. The agent+BM25 used 5.79 calls and 101K tokens per question; the file agent used 36.12 calls and 895K. [arXiv 2607.26497](https://arxiv.org/abs/2607.26497)
- Giving the agent a graph index did not help: at 21,614 documents, agent over HippoRAG 2 scored 59.6 (56.0 without the agent), agent over files 71.2. [arXiv 2607.26497](https://arxiv.org/abs/2607.26497)
- By question type at 50.2M tokens, the file agent beat one-shot BM25 on "completeness" questions (56 vs 27). A graph led only on "miscellaneous" questions. [arXiv 2607.26497](https://arxiv.org/abs/2607.26497)
- Paraphrased questions hurt BM25. At 1,144 documents: BM25 63.9, file agent 73.3, dense 51.8. [arXiv 2607.26497](https://arxiv.org/abs/2607.26497)

**Evidence FOR graphs**
- RAGSearch, INDEPENDENT (April 2026). One-shot retrieval on multi-hop Wikipedia questions: the best of five graph variants beats dense by 27.23 points on average (HotpotQA 19.00 to 46.70; 2Wiki 35.53 to 62.56; MuSiQue 20.99 to 47.95). On general questions the gain is 0.47 points. [arXiv 2604.09666](https://arxiv.org/abs/2604.09666)
- The same study: the gap shrinks as the model gets stronger. For search-trained agents it falls from 14.70 (3B) to 9.75 (7B). With a 32B agent: HotpotQA 40.85 vs 47.01, MuSiQue 18.95 vs 42.37, single-hop NQ 51.80 vs 50.50 (dense ahead). The baseline is dense only, with no BM25 or hybrid. [arXiv 2604.09666](https://arxiv.org/abs/2604.09666)
- GraphRAG-Bench, INDEPENDENT (ICLR 2026). RAG+rerank vs HippoRAG 2, "Novel" set: fact lookup 60.92 vs 60.14, complex reasoning 42.93 vs 53.38, summarising 51.30 vs 64.10. "Medical" set: 64.73 vs 66.28, 58.64 vs 61.98, 65.75 vs 63.08. MS-GraphRAG falls behind on fact lookup (49.29 and 38.63), as does RAPTOR (49.25 and 54.07). [arXiv 2506.05690](https://arxiv.org/abs/2506.05690)
- HippoRAG 2, AUTHORS (Llama-3.3-70B, corpora of 4,000-23,000 passages). Average F1 over seven sets: HippoRAG 2 59.8, best dense embedder (NV-Embed-v2) 57.0, BM25 47.7, GraphRAG 49.6, RAPTOR 48.8, LightRAG 6.6. So the older structured methods lose to a strong embedder even in this paper. [arXiv 2502.14802](https://arxiv.org/abs/2502.14802)

**Evidence AGAINST, or showing the gain is mostly something else**
- Han et al., INDEPENDENT (v3, March 2026). MultiHop-RAG accuracy with an 8B model: RAG 67.02, GraphRAG local 69.01, HippoRAG 2 70.27, RAPTOR 68.78. When plain RAG is given the same number of context tokens, it ties GraphRAG local (71.01 vs 71.17 with 70B; 69.33 vs 69.01 with 8B). [arXiv 2502.11371](https://arxiv.org/abs/2502.11371)
- The same study: extracted graphs contained only about 65.5-65.8% of the answer entities. Refusing unanswerable questions correctly: RAG 96.01%, GraphRAG local 80.07%, GraphRAG global 19.27%. [arXiv 2502.11371](https://arxiv.org/abs/2502.11371)
- "How Significant Are the Real Performance Gains?", INDEPENDENT. LightRAG's published win rate over naive RAG was 66.70% (Agriculture set); after removing judge biases it was 39.06%. Most gaps between methods were under 8%. The authors still find graph gains grow with dataset size and on broad questions. [arXiv 2506.06331](https://arxiv.org/abs/2506.06331)
- RIT-RAG, by a competing tree method (October 2026). Two graph methods beat plain RAG on support articles (HyperGraphRAG 87.5 vs 79.5, Haiku) but fell far below it on long papers (44.8 vs 72.0) and financial filings (29.3 vs 41.3). [arXiv 2610.11370](https://arxiv.org/abs/2610.11370)
- LinearRAG claims zero LLM tokens at indexing (AUTHORS, seen only as an abstract). [arXiv 2510.10114](https://arxiv.org/abs/2510.10114) The independent scale test found it the weakest method that could be built at 25.6M tokens (34.3). [arXiv 2607.26497](https://arxiv.org/abs/2607.26497)

**On law**
- Third-party legal test, INDEPENDENT (2025, three EU directives and three Indonesian regulations). Accuracy / share of good answers: LightRAG Mix 0.86 / 89.23%; naive RAG 0.82 / 86.51%; HippoRAG 2 0.78 / 76.53%; LightRAG Local 0.65 / 60.13%; graph-only index 0.57 / 51.22%. Index time: 5.9 s naive, 120 s HippoRAG 2, 397 s LightRAG. Query time: 1.76 s naive, 9.31 s LightRAG Mix. [CEUR Vol-4079, paper 6](https://ceur-ws.org/Vol-4079/paper6.pdf)
- In that test the graph-only index lost the link between tax bracket and tax rate in one regulation: 0.51, against 0.90 once the source text was added. [CEUR Vol-4079, paper 6](https://ceur-ws.org/Vol-4079/paper6.pdf)
- RAPTOR on the German Civil Code, INDEPENDENT (525 lay questions, 2,455 sections). Recall@10 was 0.47 for subsections and 0.46 for whole sections. RAPTOR landed mid-table, and section units were significantly better than every non-structural strategy. Build time: 51 seconds for sections, 3-6 hours for RAPTOR. [arXiv 2605.19806](https://arxiv.org/abs/2605.19806)

**Measured index cost**

| Method | LLM tokens to index a ~56k-token book ([arXiv 2506.05690](https://arxiv.org/abs/2506.05690)) | $ and hours per 1M corpus tokens, GPT-4o-mini ([arXiv 2604.09666](https://arxiv.org/abs/2604.09666)) |
|---|---|---|
| MS-GraphRAG | 654,673 | $13.19 / 1.72 h |
| LazyGraphRAG | 591,150 | not tested |
| KET-RAG | 517,551 | not tested |
| LightRAG | 474,172 | not tested |
| HippoRAG 2 | 329,993 | $2.85 / 1.19 h |
| Fast-GraphRAG | 251,817 | not tested |
| RAPTOR | 115,541 | $6.38 / 1.70 h |
| HypergraphRAG | not tested | $3.93 / 1.37 h |
| LinearRAG | not tested | $0 / 0.68 h |

- Query cost, prompt tokens per question on "Novel": plain RAG 879, HippoRAG 2 1,008, RAPTOR 3,441, MS-GraphRAG local 38,707, LightRAG 100,832, MS-GraphRAG global 331,375. [arXiv 2506.05690](https://arxiv.org/abs/2506.05690)
- At Claude Haiku 4.5 prices ($1 in, $5 out), graph extraction over a 48.5M-token corpus is estimated at $1,300-1,700. The authors scaled this up linearly and did not run it at that size. [arXiv 2610.11370](https://arxiv.org/abs/2610.11370)
- Microsoft claims LazyGraphRAG indexes at the cost of vector RAG, 0.1% of full GraphRAG (VENDOR, seen only as a search snippet). [Microsoft Research](https://www.microsoft.com/en-us/research/blog/lazygraphrag/)

### Inferences
- Projected LLM tokens to index 25-30M tokens. This is my extrapolation, not a measurement. Column A scales the 56k-token book ratio linearly; column B uses the fitted growth curves from the scale test.

| Method | A: book ratio | B: scale-test fit | $ at GPT-4o-mini (linear) |
|---|---|---|---|
| MS-GraphRAG | 292-351M | 418-495M | $330-396 |
| LightRAG | 212-254M | 1.3-1.7B | no data |
| HippoRAG 2 | 147-177M | 115-138M | $71-86 |
| Fast-GraphRAG | 112-135M | no data | no data |
| RAPTOR | 52-62M | no data | $160-191 |

- At the measured single-instance speeds, column B means about 3 hours for HippoRAG 2, about 3 days for MS-GraphRAG and about 19-24 days for LightRAG.
- A frontier model for extraction would multiply these dollar figures. The real objections are answer quality at this size, lossy extraction, and monthly re-extraction and re-merging.
- The three findings fit together: graphs help when one-shot dense retrieval cannot bridge two documents. An assistant that can search repeatedly already does much of that bridging.
- LazyGraphRAG's vendor cost claim does not match the 591,150 tokens measured in GraphRAG-Bench. The benchmark may have used a different implementation.
- Do not cite GraphRAG-Bench's claim that RAG reasoning collapses as the corpus grows (58.64 to 43.20). In its Table 12 the "small" RAG row is identical to the Medical row of Table 2, while the HippoRAG 2 row matches Novel. This is my reading of the tables and looks like a mix-up.

### Gaps
- No test of any GraphRAG-family method on a statute corpus of 25-30M tokens was found.
- The scale test uses enterprise documents with strong exact-word anchors, a small embedder, and no hybrid+rerank baseline. Its gold answers were pooled from BM25, dense and file-agent candidates, which may disadvantage graphs. It is a preprint.
- No measurements of the cost of monthly updates to an existing graph were found.
- Not read in full, so not used: arXiv 2606.25656, 2602.23371, 2607.11683 (RAGU), 2601.08773. Seen only in search results: arXiv 2605.18770, which claims agentic GraphRAG beats agentic vector RAG on financial data.

## 2. Navigation by an LLM through a tree or table of contents (PageIndex and similar)

### Takeaway
Trees work well inside a document that has already been found, and poorly as the only way into a large corpus. The best 2026 result combines both: search the whole corpus first, then show the agent where the hits sit in the table of contents.

### Cited Findings

**PageIndex, VENDOR claims**
- 98.7% on FinanceBench against about 50% for vector RAG, and about $0.001 per page to index. No figures are given for search across many documents. [PageIndex repository](https://github.com/VectifyAI/PageIndex)
- Vendor benchmark, 40 annual reports, 100 questions, 41 configurations of 25 models. Accuracy depends heavily on the model and reasoning level: Claude Opus 5.5 98.7% at max ($128.49 per 100 questions) and 90.0% at medium ($65.79); GPT-6.1 Sol max 96.7% ($34.36); GPT-6 Luna medium 73.3% ($1.46). The README gives no BM25 or vector baseline. [PageIndex benchmarks](https://github.com/VectifyAI/pageindex-benchmarks/tree/main/financial-qa)

**PageIndex tested by others**
- RIT-RAG (October 2026; the authors promote a competing method and adapted PageIndex to many documents themselves). Accuracy with Haiku / GPT-5-class / Luna [arXiv 2610.11370](https://arxiv.org/abs/2610.11370):

| Corpus | Size | Plain RAG (k=5) | Agentic search | PageIndex | RIT-RAG |
|---|---|---|---|---|---|
| WixQA | 3.09M tokens | 79.5 / 86.0 / 82.5 | 84.5 / 91.0 / 91.0 | 93.0 / 93.5 / 90.5 | 95.0 / 96.0 / 95.5 |
| QASPER | 10.6M tokens | 72.0 / 77.2 / 73.7 | 86.2 / 85.6 / 85.7 | 76.0 / 75.2 / 77.0 | 88.6 / 88.5 / 89.2 |
| FinanceBench | 48.5M tokens, 364 filings, 129,973 chunks | 41.3 / 49.3 / 48.0 | 74.0 / 76.0 / 75.3 | 72.0 / 75.3 / 66.7 | 84.0 / 84.0 / 85.3 |
| EntDocs | 3.81B tokens | 43.2 / 57.4 / 52.1 | 73.5 / 75.4 / 77.0 | 57.4 / 63.1 / 69.4 | 81.4 / 83.9 / 89.0 |

- The stated reason: PageIndex commits to one document and cannot recover if it is the wrong one. Its recall on QASPER was 50.4% against 85.5% for agentic search, with precision of 54.9% against 17.3%. [arXiv 2610.11370](https://arxiv.org/abs/2610.11370)
- Showing the agent the place of its hits in the tree, instead of bare chunks, with the same retriever and the same 10-call budget, added 4.5-10.5 points on WixQA and 2.4-3.5 on QASPER. [arXiv 2610.11370](https://arxiv.org/abs/2610.11370)
- Preparing the tree cost $773 for the 364 filings, where structure had to be guessed by an LLM. It cost $0 where the existing structure and titles were used. Per question: RIT-RAG 5.7-13.3 cents, agentic search 1.3-6.3 cents. RIT-RAG ignores cross-links between nodes. [arXiv 2610.11370](https://arxiv.org/abs/2610.11370)

**Other tests**
- AGAINST trees: on 1,200 SEC filings and 150 questions, agentic hybrid vector RAG won 68% of pairwise comparisons against table-of-contents traversal. One tree cost 299,622 tokens ($0.97) without summaries or 667,333 ($6.12) with them, on GPT-4o. [arXiv 2511.18177](https://arxiv.org/abs/2511.18177)
- FOR trees, tiny sample (22 questions, six of them legal and about contracts): tree 0.900 vs vector 0.845; cross-reference recall 100% vs 91.7%. On FinanceBench (n=50): 0.938 vs 0.821. [arXiv 2604.14222](https://arxiv.org/abs/2604.14222)
- Vector plus tree (54 questions, 61 papers): both 0.925, vector layer without the tree 0.904, tree alone over all documents 0.811, dense 0.870. Confidence intervals overlap. [arXiv 2607.23006](https://arxiv.org/abs/2607.23006)
- Browsing files without a global index falls from 77.4 to 30.7 as the corpus grows from 1.7M to 601M tokens. BM25 overtakes it at around 10M tokens. [arXiv 2607.26497](https://arxiv.org/abs/2607.26497)

**On statutes**
- German law, ICAIL 2026: both arms first identify the act and filter by date, then pick articles either by embeddings or by an LLM reading the act's table of contents. On questions about post-cutoff amendments the difference was not statistically significant on any metric. [arXiv 2605.23497](https://arxiv.org/abs/2605.23497)
- Multi-provision questions leaned towards the table of contents. Claude Opus 4.5: correct outcome 78.57 vs 73.81, correct version 66.67 vs 52.38, correct legal basis 34.52 vs 20.24. These questions were written by showing an LLM the table of contents, which favours that method. [arXiv 2605.23497](https://arxiv.org/abs/2605.23497)
- In a Thai legal agent the hierarchy was browsed in 25 of 50 questions, while full-text search was used in 49 and fetch-by-number in 50. [FourCorners, ACL 2026 Industry](https://aclanthology.org/2026.acl-industry.124.pdf)
- Practitioner report from a legal RAG competition on 303 documents (4,244 pages): the flat page-level pipeline fell from 0.791 on 30 documents to 0.457. The author blames long documents swamping results and similar documents being confused, and proposes choosing the document first. The figures come from an automated page summary. [Habr 1014758](https://habr.com/ru/articles/1014758)

### Inferences
- The FinanceBench row above is the closest check of PageIndex near our size (129,973 chunks against our 150,000). PageIndex scored 67-75%, no better than simple agentic search, against the vendor's 98.7% on a much smaller set-up.
- Statutes already have a tree (act, chapter, article, part), so the tree costs nothing to build. The useful step is to return every hit with its path and neighbouring headings, and to let the assistant open the act's table of contents.
- The ICAIL result means the choice between embeddings and table of contents inside a known act matters little. Finding the right act and version matters more.

### Gaps
- No independent test of PageIndex on statutes was found, and none by a party without a competing method at this scale.
- A Vietnamese paper on tree traversal plus knowledge graph for law could not be opened (bot protection, not bypassed): [FAIA 260735](https://journals.sagepub.com/doi/10.3233/FAIA260735). Its search summary says traversal is precise on the right branch but misses content outside it. No numbers were obtained.
- No study was found that adds tree context to hits on a three-level statute corpus.

## 3. LLM-written wikis and compiled summaries: evaluations and the risk for law

### Takeaway
Compiled wikis help connect topics across documents, but they cost far more to build, and unsupervised compilation loses facts badly. No evaluation of an LLM wiki over statutes was found; the evidence supports using such pages only as a map to the exact text.

### Cited Findings
- Preregistered comparison, INDEPENDENT (May 2026; 24 papers, 13 questions, Claude Opus 4.7). The wiki was better at linking papers (+6.25 points of 10). RAG with question decomposition closed 88-94% of that gap with 3.4 times fewer query tokens. [arXiv 2605.18490](https://arxiv.org/abs/2605.18490)
- Its cost: 904.9M tokens to compile the wiki against 1.40M to index for RAG (645 times), and 1,651,357 against 78,093 query tokens (21 times). [arXiv 2605.18490](https://arxiv.org/abs/2605.18490)
- Its citation quality, claims fully supported by the cited source: RAG 53.8%, wiki 41.5%, decomposed RAG 32.4%. On multi-hop questions: RAG 76.0%, wiki 40.0%. The author withdrew an earlier pro-wiki citation result as a truncation bug, and the scorer missed its own human-agreement threshold. [arXiv 2605.18490](https://arxiv.org/abs/2605.18490)
- WiCER (2026; 17 domains, 6,800 questions). Blind LLM compilation scored 2.14-2.32 of 5, against 3.46 for raw full context and 3.63 for RAG. Total failures were 53-60%, against about 17% for raw text. The compiler was asked for a 75% size target and kept 35.4%. [arXiv 2605.07068](https://arxiv.org/abs/2605.07068)
- The authors' repair loop, which tests the wiki with questions and rewrites it, cut failures from 55.1% to 24.8% but still trailed raw text (3.24 vs 3.47). [arXiv 2605.07068](https://arxiv.org/abs/2605.07068)
- Course materials (December 2026; 100 questions, claude-opus-5). Wiki navigation 9.84 vs vector RAG 9.71, a difference of +0.13 [-0.07, +0.32]. On cross-page questions +0.47 [0.24, 0.73], with all needed facts in context for 87% vs 53%. The RAG baseline embedded only the first 384 word-pieces of each chunk. [arXiv 2612.02851](https://arxiv.org/abs/2612.02851)
- LLM-Wiki agent, AUTHORS. F1 on HotpotQA / MuSiQue / 2Wiki: wiki .839 / .739 / .911, HippoRAG 2 .805 / .624 / .831, dense .764 / .611 / .815. The wiki had a larger query budget. Questions needing many documents: 55.4 vs 46.5 (HippoRAG 2) and 30.4 (BM25); single-document questions: 76.0 vs 78.3 and 75.4. [arXiv 2605.25480](https://arxiv.org/abs/2605.25480)
- That paper's own error log lists seven kinds of compile error, including unsupported facts, dangling links and contradictions between pages. [arXiv 2605.25480](https://arxiv.org/abs/2605.25480)

**Nearest evidence for law**
- On the German Civil Code, summary-tree and cluster methods trailed plain article units. The authors' suggested reason: provisions placed under one summary can share a topic yet differ in decisive details, for example when one sets a rule and another its exception. [arXiv 2605.19806](https://arxiv.org/abs/2605.19806)
- A graph-only index of a tax regulation lost which rate belongs to which bracket (0.51 vs 0.90 with source text). [CEUR Vol-4079, paper 6](https://ceur-ws.org/Vol-4079/paper6.pdf)
- When only part of the needed law is supplied, models often answer anyway. Correct refusal: Qwen3-32B 54.38%, GPT-4o 72.10%. [SearchFireSafety, ACL 2026](https://arxiv.org/abs/2604.06173)

### Inferences
- What compression drops first (conditions, exceptions, numbers, time limits) is what decides a legal question. A wiki page must never be the quoted source.
- A safe form is a topic page listing act, article number, validity dates and a one-line reason, with quotes fetched from the stored text. It can be checked automatically: every reference must resolve to an article in force.
- At 645 times the ingest cost, scaled naively, 25-30M tokens would need billions of LLM tokens. A small set of topic maps for frequent questions is realistic; a full wiki is not.
- Monthly amendments make stale pages a separate risk. Each page needs the list of articles it depends on, so that a change to any of them triggers a rebuild.

### Gaps
- No evaluation of LLM-compiled wikis or summaries over statutes was found. One dedicated search for studies of LLM summaries of statutes also found none.
- All wiki studies are small in corpus or question count, and most use an LLM judge.
- No measured rate of stale or wrong wiki pages under regular updates was found.

## 4. Law-specific structure: legal units, citation graphs, levels of norms, versions in time, Akoma Ntoso and ELI

### Takeaway
The largest measured benefit comes from validity dates, followed by indexing by article and part and covering every level of law. Citation graphs add only 1-5 points to retrieval and are best offered as a tool, not as automatic expansion. No measured benefit of Akoma Ntoso or ELI was found.

### Cited Findings

**Versions in time (strongest evidence)**
- French tax code, 32,436 article versions, 209 questions, 11 models (ICML 2026 workshop, AUTHORS). No retrieval 3.0%, RAG over current text only 2.7%, date-aware retrieval 98.3%, correct version supplied 99.1%. The method uses no graph: hybrid search finds the article, then the version is chosen by date. [FiscalQA Pro](https://arxiv.org/abs/2608.09393)
- Its limits: questions were selected so that models fail without the right version, and 83.7% of them name the article number. [FiscalQA Pro](https://arxiv.org/abs/2608.09393)
- US federal regulations, 805 amendment pairs, 3,220 questions (AACL 2026, AUTHORS). Recall@1 on the 644-question test: BM25 0.31%, BM25 with date filter 2.80%, citation+hybrid+date 9.16%, a retriever that first identifies the act, then the date, then the rule 30.90%. [LawInForce-eCFR](https://aclanthology.org/2026.aacl-long.42.pdf)
- Its ablation on all 3,220 questions: Recall@1 falls from 19.97% to 7.42% without the date step and to 9.13% without identifying the act. Recall@10 is 97.39% when the question cites the provision and 0.37% when it does not. [LawInForce-eCFR](https://aclanthology.org/2026.aacl-long.42.pdf)
- Correct text was not enough there: average answer accuracy was 53.8% even with the right provision supplied, on open models of up to 32B. [LawInForce-eCFR](https://aclanthology.org/2026.aacl-long.42.pdf)
- German law, amendments after the model's cutoff. Claude Sonnet 3.7 correct outcome: 24.35% alone, 63.48% with web search, 83.48-86.96% with date-filtered retrieval. [arXiv 2605.23497](https://arxiv.org/abs/2605.23497)
- SAT-Graph RAG, a temporal knowledge graph of the Brazilian Constitution, is a case study without scores. [arXiv 2505.00039](https://arxiv.org/abs/2505.00039)
- J-KGRAG (Brazil, 42 acts, 53 questions, AUTHORS, abstract only). A graph step that fetches amending acts gave +75% factual accuracy and +16% correctness over naive RAG. [DOI 10.5753/latinoware.2025.16269](https://doi.org/10.5753/latinoware.2025.16269)

**Legal units as fragments**
- German Civil Code: subsection and section units beat every non-structural method (Recall@10 0.47 and 0.46). [arXiv 2605.19806](https://arxiv.org/abs/2605.19806)
- 58 German codes, 12,037 court cases. Recall per 1,000 words: numbered item 3.25, sentence 3.20, subsection 1.93, fixed 100 words 1.10, whole section 0.85. The metric favours small units by design. [arXiv 2610.13695](https://arxiv.org/abs/2610.13695)

**Citation graph and hierarchy as a ranking signal**

| Test | Without | With | Source |
|---|---|---|---|
| Korean fire-safety law, 876 real questions, BGE-M3, Recall@10 | 53.77 | 54.70 | [arXiv 2604.06173](https://arxiv.org/abs/2604.06173) |
| Same, weaker embedder (Qwen3-0.6B), Recall@10 | 48.70 | 53.26 | [arXiv 2604.06173](https://arxiv.org/abs/2604.06173) |
| Italian law, 895 questions, hierarchy only, Recall@5 | 76.02 | 77.80 | [JuriFindIT, EACL Findings 2026](https://aclanthology.org/2026.findings-eacl.221.pdf) |
| Same, hierarchy plus article references, Recall@5 | 76.02 | 77.12 | [JuriFindIT](https://aclanthology.org/2026.findings-eacl.221.pdf) |
| Same, hierarchy only, Recall@100 | 91.29 | 90.55 | [JuriFindIT](https://aclanthology.org/2026.findings-eacl.221.pdf) |

- Automatically adding every cited article: small gains if extra text is free (2.27 to 2.40). Once added words are charged, every expansion is worse than no expansion (subsection plus parent: 1.36 to 0.36). Only references inside one code were covered. [arXiv 2610.13695](https://arxiv.org/abs/2610.13695)
- African francophone statutes, AUTHORS (50 documents, 263 questions, 8B model). Correct citation 93.9% vs 25.9% for one-pass hybrid RAG; without the graph 71.97%. Only the full system was told to cite, and two tables disagree on one score (89.3% vs 96.2%). Outdated law was its main unresolved error. [LaTeLL 2026, paper 33](https://aclanthology.org/2026.latell-1.33.pdf)
- LegalGraphRAG, AUTHORS (Chinese criminal charge prediction): 49.5 vs 43.1 for both RAPTOR and HippoRAG 2, 33.3 for naive RAG and 30.5 for LightRAG. Removing the hierarchy cost 7.2 points. [arXiv 2605.28120](https://arxiv.org/abs/2605.28120)

**A purpose-built legal graph with a frontier agent (closest to the target setting)**
- FourCorners, AUTHORS: Thai law, 4,118 laws, 6,561 versions, daily updates, 50 tax questions, the same Claude 4.6 Opus agent in every arm. [ACL 2026 Industry](https://aclanthology.org/2026.acl-industry.124.pdf)

| Arm | Sections searched | Precision | Recall | F1 | $ per question | Seconds |
|---|---|---|---|---|---|---|
| Legal graph + full text + fetch by number | 271,893 | 0.751 | 0.983 | 0.812 | 1.21 | 173 |
| Agentic vector RAG | 5,127 | 0.591 | 0.952 | 0.685 | 1.28 | 320 |
| MS GraphRAG | 5,127 | 0.720 | 0.868 | 0.761 | 0.76 | 401 |
| Web search | open web | 0.616 | 0.836 | 0.666 | 1.32 | 207 |

- Against MS GraphRAG the recall gain is significant (p<0.001) but the F1 gain is not (p=0.065). No test against agentic RAG is reported. [ACL 2026 Industry](https://aclanthology.org/2026.acl-industry.124.pdf)
- Tool use over 50 questions: fetch by number 50, full-text search 49, hierarchy 25, cross-references 8, versions 1. [ACL 2026 Industry](https://aclanthology.org/2026.acl-industry.124.pdf)

**Levels of norms**
- German public law, 81 exam cases (JURIX 2026): 38.7% of the cited norms are state law. A federal-only index caps recall at 54.2%; federal plus Bavarian law raises the cap to 91.3%. [GPBam](https://arxiv.org/abs/2611.18981)
- Realised gain from adding state law was small: Recall@10 2.28 to 3.50 overall, and 0 to 4.31 for state norms. [GPBam](https://arxiv.org/abs/2611.18981)

**Akoma Ntoso and ELI**
- One extended search found no JURIX 2025-2026 or other study measuring a question-answering gain from these formats. FourCorners describes them as interchange formats, not as construction methods. [ACL 2026 Industry](https://aclanthology.org/2026.acl-industry.124.pdf)

### Inferences
- Dates should be a hard filter applied by the system, not something ranking is trusted to learn. The French and US results agree on this, though both use questions built to expose version errors.
- The LawInForce split (97.39% vs 0.37%) shows that finding the right act from a question that does not name it is the harder problem. Act-level search and act summaries for routing address that; a citation graph does not.
- The FourCorners gain cannot be credited to graph edges. Its arm also had full-text search and fetch-by-number, while the RAG arm had vectors only, and cross-references were used in 8 of 50 questions.
- For three levels, store level, issuing body, territory and validity dates as fields. Search each level separately, so that a federal act does not push out a municipal one. This is my reading of the GPBam recall caps, not a tested design.
- Akoma Ntoso and ELI are useful as a naming scheme for acts, articles and versions. Their benefit would come through exact lookup and date filtering.

### Gaps
- No benchmark covering municipal law was found, and none that tests which norm wins when levels conflict (higher law, special law, later law). One targeted search found neither.
- A Springer chapter on retrieving definitions from legislative XML with point-in-time filtering was seen only as a search summary, without baseline numbers: [link](https://link.springer.com/chapter/10.1007/978-3-032-02225-7_13).
- An ITMO University paper (2026) proposes a tree plus citation graph for Russian legal and contract texts. It was opened and has no corpus-level results: two toy tests and two worked examples. [NTV ITMO 26(4)](https://ntv.ifmo.ru/file/article/24358.pdf)
- No benchmark of graph retrieval on Russian law with measured results was found.
- The German study says removing the date filter hurt substantially but gives no figure in the part read.

## 5. Multi-hop legal questions: which method finds complete sets of norms best?

### Takeaway
Splitting the question into sub-questions and rewriting each into statute-like wording gives the largest measured gain, larger than adding a graph. Even the best published method finds the exact full set only about one time in three on a 32B model. For "find every norm" tasks, having an LLM check every candidate provision beats search.

### Cited Findings

**Exact full set of provisions (KoBLEX, 226 Korean questions, 1-3 steps, Qwen3-32B)**

| Method | F1 | Exact full set |
|---|---|---|
| Search with the question as written | 21.50 | 7.08% |
| Interleaved reasoning and search (IRCoT) | 20.42 | 4.42% |
| ParSeR (LLM drafts the likely provision, then searches) | 46.24 | 17.70% |
| Decompose-and-Refine | 58.63 | 34.51% |

- Sources: the first three rows, AUTHORS of ParSeR [arXiv 2509.01324](https://arxiv.org/abs/2509.01324); the last row, AUTHORS [arXiv 2605.24454](https://arxiv.org/abs/2605.24454). The later paper reports a higher IRCoT F1 (29.65) with the same exact-set rate.
- A stronger model helps: ParSeR with GPT-4o reaches F1 59.41 and 26.99% exact sets. [arXiv 2509.01324](https://arxiv.org/abs/2509.01324)
- Ablation: decomposition alone 45.44 / 26.55%, rewriting alone 46.74 / 19.03%, both 58.63 / 34.51%. BM25 or dense underneath made almost no difference (58.63 vs 58.20). No graph is used. [arXiv 2605.24454](https://arxiv.org/abs/2605.24454)

**Graph against no graph on multi-document regulation (ViHERMES, AUTHORS, 1,560 Vietnamese health-law questions)**
- Recall@5: BM25 .2617, dense .3241, hybrid .3989, IRCoT .4254, RAPTOR .5563, LightRAG .7256, HippoRAG 2 .8032, the authors' graph system .8461. [arXiv 2602.07361](https://arxiv.org/abs/2602.07361)
- Ablation: replacing the graph with flat hybrid search gives .7955; removing the query interpreter gives .6134. So the graph adds about 5 points and query interpretation about 23. [arXiv 2602.07361](https://arxiv.org/abs/2602.07361)
- The questions were LLM-generated from groups of provisions chosen by embedding clusters and a similarity graph. [arXiv 2602.07361](https://arxiv.org/abs/2602.07361)

**Finding every relevant norm (STARA, Stanford, AUTHORS, 1,647 questions on US state unemployment law)**

| System | Accuracy | Precision | Recall | F1 |
|---|---|---|---|---|
| STARA | .83 | .76 | .87 | .81 |
| STARA, after correcting errors in the expert key | .92 | .94 | .89 | .91 |
| Best plain RAG | .66 | .57 | .81 | .67 |
| Westlaw AI | .58 | .50 | .91 | .64 |
| Lexis+ AI | .64 | .69 | .29 | .41 |

- Table source: [arXiv 2603.03300](https://arxiv.org/abs/2603.03300)
- Method: keep the statute's hierarchy, attach definitions, cross-references and parent provisions to each provision, optionally filter by pattern, then let an LLM judge every remaining provision. [arXiv 2603.03300](https://arxiv.org/abs/2603.03300)
- 135 of its 181 apparent false positives were real provisions that the human experts had missed. [arXiv 2603.03300](https://arxiv.org/abs/2603.03300)

**Agents, and the ceiling**
- With a frontier agent on Thai tax law, recall was 0.983 with legal graph and full text, 0.952 with vectors alone, 0.868 with MS GraphRAG. [ACL 2026 Industry](https://aclanthology.org/2026.acl-industry.124.pdf)
- German exam cases need about 52 norms each. Recall@50: hybrid search 8.52%; adding provisions named by the LLM and looked up by exact number 16.49%; adding norm lists from court headnotes 23.92%. [GPBam](https://arxiv.org/abs/2611.18981)
- Better recall barely improved the written answers there: at most 4.1 points, and only 2-6 points with 91.31% of the norms supplied. [GPBam](https://arxiv.org/abs/2611.18981)
- Extra irrelevant norms hurt. Adding six irrelevant documents cut article accuracy from 74.7 to 46.8 in a Chinese charge-prediction test. [arXiv 2605.28120](https://arxiv.org/abs/2605.28120)

### Inferences
- Suggested order for a multi-norm question, by strength of evidence: (1) split it into general rule, special rule, exceptions, definitions and regional or municipal rules; (2) let the assistant name likely articles and fetch them by number; (3) search each part in statute-like wording; (4) open whole articles and follow their references; (5) for "list all" tasks, have an LLM check every provision in a filtered set.
- The fixed checklist in step 1 is my adaptation of the decomposition results. No source tested that exact split.
- A citation index by act and article number, extracted with rules and not by an LLM, supports steps 2 and 4 at almost no cost. The assistant should call it when an article refers elsewhere.
- Overall for the target setting: BM25 plus dense search over article and part units, with date, level and territory filters, exact lookup, table-of-contents view and a "what this cites / what cites this" tool. An LLM-extracted entity graph is not justified as the main index on current evidence.
- What would change this view: a test on the project's own multi-norm questions where an agent with these tools still misses norms that a graph would reach.

### Gaps
- No benchmark was found that scores general rule, special rule, exception and definition separately.
- FourCorners is the only frontier-agent comparison of graph and non-graph retrieval on law that was found. It has 50 questions and was run by the system's builders.
- Decomposition results come from models of about 27-32B and GPT-4o. How much an explicit decomposition step adds for a December 2026 frontier model that already searches repeatedly is not measured in anything found.
- STARA's cost per question for checking every provision was not captured, so its price on 150,000 fragments is unknown.
