# Retrieval when the searcher is a frontier-model agent (state: 27 December 2026)

Reading guide
- [V] = vendor-reported, or authors sell the thing being tested. [P] = arXiv preprint. [PR] = peer-reviewed venue stated.
- BCP = BrowseComp-Plus: 830 hard short-answer questions, fixed corpus of 100,195 English web documents. Average document 5,179 words in the benchmark paper ([source](https://arxiv.org/html/2508.06600v1)); 7,846 tokens, or 2.77M passages of up to 250 words, in a later paper ([source](https://arxiv.org/html/2602.21456v2)). Total about 750M tokens ([source](https://arxiv.org/html/2603.20432)).
- BCP numbers from different papers use different LLM judges, question subsets (100 / 200 / 830) and harnesses. Compare inside one paper, not across papers. Example: the same GPT-5 + BM25 run is 55.9%, 58.3% or 57.6% depending on the judge.
- Most papers were read through an extraction tool. I re-checked key figures against the page text for: BM25 Wins at Scale, Pi-Serini, DCI, RISE, Coding Agents as Long-Context Processors, GreekBarRetrieval, Self-Index, RARG, DR-DCI, RLM, BRIGHT-Pro. Other tables were not re-checked cell by cell.

## 1. With a frontier agent in the loop, how much does the retriever still matter?

### Takeaway
It still matters, but less than in one-shot RAG, and it shows up more in evidence recall, number of calls and cost than in final answer quality. With a plain "top-5 snippets" tool, the retriever moves GPT-5 by 14 points (BM25 to dense) to 22 points (BM25 to late interaction). With a better harness (deep ranking, read-document tool, shell) the same model with tuned BM25 or with plain ripgrep reaches the same or a higher level.

### Cited Findings

**BCP original table, top-5 results, 512-token snippets, no read tool [PR, ACL 2026]** — [BrowseComp-Plus](https://arxiv.org/html/2508.06600v1)

| Agent | Retriever | Accuracy % | Evidence recall % | Search calls | API cost, full run |
|---|---|---|---|---|---|
| GPT-5 | BM25 (default settings) | 55.90 | 61.70 | 23.23 | $400 |
| GPT-5 | Qwen3-Embedding-8B | 70.12 | 78.98 | 21.74 | $361 |
| o3 | BM25 | 49.28 | 56.64 | 25.93 | $836 |
| o3 | Qwen3-Embedding-8B | 63.49 | 73.24 | 23.97 | $741 |
| Opus 4 | BM25 | 15.54 | 22.96 | 11.22 | $2,044 |
| Opus 4 | Qwen3-Embedding-8B | 36.14 | 50.84 | 10.24 | $1,842 |
| Gemini 2.5 Pro | BM25 | 19.04 | 22.81 | 7.44 | n/a |
| Gemini 2.5 Pro | Qwen3-Embedding-8B | 28.67 | 35.31 | 6.04 | n/a |

- Ceiling check: when all positive documents are supplied, GPT-4.1 reaches 93.49%, so finding evidence was the bottleneck — [BrowseComp-Plus](https://arxiv.org/html/2508.06600v1)

**Late interaction, same benchmark [V: LightOn sells and publishes the model]** — [Agent-ModernColBERT model card](https://huggingface.co/lightonai/Agent-ModernColBERT)

| Agent | Retriever | Read tool | Accuracy % | Recall % | Search calls |
|---|---|---|---|---|---|
| GPT-5 | BM25 | no | 57.59 | 61.70 | 23.23 |
| GPT-5 | Qwen3-Embedding-8B | no | 71.69 | 78.98 | 21.74 |
| GPT-5 | Reason-ModernColBERT (150M params) | no | 79.52 | 83.52 | 19.31 |
| GPT-5 | Reason-ModernColBERT | yes | **87.59** | 81.55 | 13.27 |
| gpt-oss-120b | BM25 | no | 29.16 | 35.50 | 19.45 |
| gpt-oss-120b | Agent-ModernColBERT | yes | 72.53 | 72.84 | 15.85 |

- Independent (non-vendor) support for late interaction with a weaker agent (gpt-oss-20b, whole documents): ColBERTv2 0.481 accuracy vs Qwen3-Embed-8B 0.421 vs default BM25 0.259. On short passages the order flips: BM25 0.572, ColBERTv2 0.521, SPLADE-v3 0.516, Qwen3-Embed-8B 0.417 — [Revisiting Text Ranking in Deep Research](https://arxiv.org/html/2602.21456v2) [P]

**Evidence that BM25 was handicapped by settings, not by being lexical**
- Pi-Serini [P, Waterloo]: BM25 tuned to k1=25, b=1, ranking depth 1000, tools `search` + `read_search_results` + `read_document`. GPT-5.5: 83.1% accuracy, 94.7% surfaced evidence recall, 19.3 tool calls, $292 for 830 questions. GPT-5: 74.6%, 90.5% recall, 15.2 calls, $95. Opus 4.7: 69.8%, 81.2% recall, 9.0 calls, $247 — [Pi-Serini](https://arxiv.org/html/2605.10848)
- Same paper, 100-question ablation with GPT-5.4: default BM25 (k1=0.9, b=0.4) 64.0% vs tuned 82.0% accuracy; surfaced recall 84.6% vs 95.7% — [Pi-Serini](https://arxiv.org/html/2605.10848)
- Second group confirms on whole documents (gpt-oss-20b): default BM25 0.259 accuracy; k1=10, b=1 gives 0.506; indexing only the first 512 tokens gives 0.513. On passages of up to 250 words default BM25 already gives 0.572 — [Revisiting Text Ranking](https://arxiv.org/html/2602.21456v2)

**The gap narrows as the agent gets stronger**
- Self-Index paper [P], base index, top-5: Gemini-3.7-Flash BM25 61.93% vs Qwen3-8B dense 68.43% (gap 6.5), calls 11.20 vs 11.16. Kimi-K2.5 50.96% vs 60.00% (9.0), calls 33.98 vs 29.94. GPT-5.4-nano 36.51% vs 52.17% (15.7). gpt-oss-120b 31.08% vs 44.94% (13.9) — [Self-Index](https://arxiv.org/html/2609.19656)
- NVIDIA [V]: with gpt-oss-120b as the agent, the nDCG@10 gap between a strong and a weak embedder shrinks by 57% on average compared with one-shot retrieval (BRIGHT 18.72 to 7.42 points; ViDoRe v3 8.53 to 3.96) — [NeMo agentic retrieval](https://arxiv.org/html/2610.05750)
- Price of that agent: Opus 4.5 used 9.2 searches, 759K input tokens and 136 s per query, against 0.67 s for one-shot retrieval — [NeMo agentic retrieval](https://arxiv.org/html/2610.05750) [V]
- Budget-limited study on HotpotQA [P]: replacing BM25 with hybrid + reranking added only +1.10 points for the strongest model (o4-mini), but +5.93 for GPT-4.1-mini and +17.86 for Qwen3-14B — [BCAS](https://arxiv.org/html/2603.08877v1)

**BRIGHT-Pro (expert-annotated BRIGHT successor) [PR, ACL 2026]** — [BRIGHT-Pro](https://arxiv.org/html/2605.04018)

| Retriever | One-shot α-nDCG@25 | Agent (GPT-5-mini, free stopping): answer quality 1-5 | Rounds |
|---|---|---|---|
| BGE-Reasoner-8B | 68.0 | 4.43 | 5.10 |
| DIVER-4B | 59.9 | 4.46 | 5.91 |
| Qwen3-8B | 49.5 | 4.49 | 6.27 |
| BM25 | 40.3 | 4.42 | 5.73 |
| ReasonIR-8B | 41.0 | 4.42 | 7.17 |

- So one-shot quality differs by 28 points, while the agent's answer quality is within about 0.16 points of 5 across all retrievers. Differences move into the number of rounds.

**Reranking under an agent**
- gpt-oss-20b on BCP passages: BM25 alone 0.572 accuracy / 0.616 recall / 30.97 searches; BM25 + monoT5 over the top 50: 0.689 / 0.716 / 27.57. Best pipeline of that study — [Revisiting Text Ranking](https://arxiv.org/html/2602.21456v2)
- gpt-oss-120b high reasoning on Qwen3-8B dense: no reranker 51.20% / 26.4 searches; LLM listwise rerank of top 50: 63.35% / 23.1 searches. Medium reasoning with reranking (57.97%) beats high reasoning without it (51.20%) — [Rerank Before You Reason](https://arxiv.org/html/2601.14224v2) [PR, Findings ACL 2026]
- Qwen3-reranker-0.6B, small enough for a laptop, over the top 50: gpt-oss-20b-high 41.38% to 52.91% — [Rerank Before You Reason](https://arxiv.org/html/2601.14224v2)
- Matching the embedder to agent behaviour can beat reranking: AgentIR-4B (embeds the agent's reasoning trace with the query) 65-67% vs 53-56% for Qwen3-4B + LLM rerank — [AgentIR](https://arxiv.org/html/2603.04384) [P]

**Where the retriever is still the hard limit**
- OBLIQ-Bench [P]: queries whose relevance has no surface wording in the document. A GPT-5.2 multi-hop agent gets Recall@100 of 0.226 / 0.106 / 0.185 on three tasks, while GPT-5.2 judging an oracle candidate pool gets 0.745 / 0.824 / 1.00. The agent recognises the right text but the tools never surface it — [OBLIQ-Bench](https://arxiv.org/html/2605.06235v1)

### Inferences
- A frontier agent compensates for a weak ranker by issuing more queries. It does not compensate when the wording never overlaps and it cannot guess the target's vocabulary.
- For fragments of about 180 tokens (30M / 150K), the BM25 long-document problem largely disappears: default BM25 was the best single retriever on 250-word passages.
- BCP's headline "dense beats BM25 by 14 points" should not be quoted without the tuning caveat.

### Gaps
- No study found that compares all five families (BM25, dense, late interaction, hybrid, reranked) under one current frontier model (GPT-5.5, Opus 5.x, Gemini 3.5 or later). The full cross-tables exist only for gpt-oss and GLM agents.
- The BCP leaderboard page loaded without rows ("Table data will be posted soon"), so a December 2026 state of the art could not be confirmed.
- BCP and BRIGHT-Pro are English, and none of these benchmarks are statutes.

## 2. Agentic keyword search or grep against vector search or RAG on prose: who wins, and where does lexical lose?

### Takeaway
Results conflict, and harness and query wording explain much of the conflict. Lexical wins or ties when the agent can iterate and the answer has recognisable wording. It loses on question-to-statute vocabulary mismatch, on concept or style queries, and when limited to one shot. In both statute studies found, vanilla BM25 lost badly to dense.

### Cited Findings

**For lexical or file tools**
- Codex with GPT-5, no retriever, corpus as files (200 questions per benchmark) [P]: BCP 88.5% vs 84.0% with an added Gemini-embedding tool vs 78.5% with an added BM25 tool vs 65.0% one-shot RAG. Natural Questions over about 3T tokens: 56.0 vs 47.0 for RAG. Adding a retriever displaced the agent's own searching (14.92 native searches down to 8-10) — [Coding Agents are Effective Long-Context Processors](https://arxiv.org/html/2603.20432)
- Direct Corpus Interaction (grep/bash only) with Sonnet 4.6 [P]: BCP 80.0% at $1,016 vs 69.0% at $1,440 for the same model with Qwen3-8B dense. It covers fewer gold documents (mean 28.0% vs 56.7%, measured with GPT-5.4 nano) but uses the ones it finds better — [DCI](https://arxiv.org/html/2605.05242)
- "Is Grep All You Need?" [P], 116 LongMemEval conversation questions: grep beat vector in 10 of 10 harness-model pairs when results were returned inline (Opus 4.6: 93.1 vs 83.6 in one harness, 76.7 vs 75.0 in Claude Code). When results were written to files, vector won 5 of 10 pairs. The authors say they do not claim grep is better in general — [paper](https://arxiv.org/html/2605.15184)
- SAGE, 200K scientific papers [P]: BM25 75.8% vs gte-Qwen2-7B 46.9% vs ReasonIR 38.7% on short questions (k=5), because the agent writes keyword-style queries. On open-ended questions the gap vanishes: 30.7 vs 33.0 in favour of dense at k=10. Agent is DR Tulu, not a frontier model — [SAGE](https://arxiv.org/html/2602.05975)
- Boolean keyword search vs agentic hybrid (BM25 + dense), Wikipedia scale [P]: 0.717 vs 0.716 with Qwen3.5-Plus; index build 1.27 h vs 52 h. With a small 4B agent hybrid leads by 0.03 — [LogicalRAG](https://arxiv.org/html/2605.27123)
- AWS study [V, P]: a keyword-only agent (Claude 3 Sonnet) reached 91.5% of RAG's answer correctness and 88% of its context recall on five small document sets, so it was below RAG; on FinanceBench it was above (about 30-33% vs 24%). Old model, corpus sizes not reported — [Keyword search is all you need](https://arxiv.org/html/2602.23368)
- Government finance document, 780 pages, 51 questions, Gemini 2.5 Pro [P]: outline + grep + read tools 58.8%, BM25 51.0% (difference not significant), hybrid + rerank 29.4%, agent with vector tool 27.5%, dense 15.7% (35.3% after tuning). The text is 87% table rows, so this is weak evidence for prose — [Beyond Top-K](https://arxiv.org/html/2608.06305)

**For dense, or for keeping both**
- Greek statutes, 6,308 articles, 283 bar-exam questions [P]. Closest analogue found: inflected language, statute articles, real questions — [GreekBarRetrieval](https://arxiv.org/html/2608.18752)

| System | Recall@100 | nDCG@10 | LLM tokens per query |
|---|---|---|---|
| BM25 + Greek stemmer | 0.36 | 0.10 | 0 |
| BM25 + one LLM reformulation | 0.60 | 0.20 | 2.9K |
| Qwen3-8B dense | 0.67 | 0.28 | 0 |
| Qwen3-8B + one LLM reformulation | 0.73 | 0.33 | 2.6K |
| Gemini-001 dense | **0.77** | 0.39 | 0 |
| Agent loop over BM25, 10 rounds (gpt-oss-120b) | 0.67 | **0.43** | 617.9K |

  - Even the 10-round BM25 agent stayed significantly below Gemini-001 on Recall@100. The authors favour reformulation followed by dense retrieval as the practical default.
  - Fusing BM25 with dense by RRF *lowered* Qwen3-8B's Recall@100 by 0.03.
- Korean fire-safety statutes, 4,467 units, 876 real citizen questions [P]: Recall@10 BM25 23.4, Qwen3-0.6B 48.7, BGE-M3 53.8. RRF fusion hurt both (45.1 and 49.8). Adding statute citation links helped (53.3 and 54.7). One-shot only, no agent — [SearchFireSafety](https://arxiv.org/html/2604.06173)
- Legal RAG Bench, 4,876 passages of an Australian criminal charge book [V: Isaacus sells the winning embedder]: swapping the embedder moved correctness by 17.5 points, swapping GPT-5.2 for Gemini 3.1 Pro by 1.6. No BM25 and no agent baseline — [Legal RAG Bench](https://arxiv.org/html/2603.01710)
- OfficeQA Pro, 89,000 pages of Treasury Bulletins [V: Databricks; P]: plain vector search was about 27% (relative) worse than file search. Chunks prefixed with document name, date and section title recovered about 21% and cut tool calls 44%. File search + contextual vectors: GPT-5.4 51.9%, Opus 4.6 53.4%, Gemini 3.1 Pro 45.1%. File search alone in the same custom agent: 51.1%, 57.1%, 42.9%. So the combination helped two models slightly and hurt Opus — [OfficeQA Pro](https://arxiv.org/html/2603.08655)
- Relevance-guided grep (embedding model orders the files and matches that ripgrep returns) [P], BCP 100 questions: GPT-5.4 91% vs 82% for the BM25-bounded shell method; GPT-5.4 mini 84% with 23.9 tool calls vs 78% with 99.1 for raw grep — [RARG](https://arxiv.org/html/2607.24223)

**Summary of where lexical loses**
- Question wording differs from statute wording: Greek and Korean results above.
- Relevance is implicit (tone, type of error, argument structure): BM25 NDCG@10 between .000 and .077 on all five OBLIQ tasks — [OBLIQ-Bench](https://arxiv.org/html/2605.06235v1)
- Whole long documents under default BM25 settings — [Revisiting Text Ranking](https://arxiv.org/html/2602.21456v2)
- Raw grep on large corpora (section 3).

### Inferences
- For statutes the strongest case for embeddings is recall on lay-language questions, not final ranking. A frontier model that knows legal vocabulary can rewrite the question into statutory terms, which is where most of BM25's gain came from (0.36 to 0.60 with a single rewrite).
- Do not assume hybrid is safely better: naive equal-weight RRF lowered recall in both statute studies, because one-shot BM25 was much weaker than the dense arm. Offering lexical and semantic search as two separate tools, or reranking the union, avoids this specific failure. This is reasoning, not a measured result.
- Exact article numbers, defined terms and cross-references are lexical by nature, so a lexical tool is needed whatever is decided on embeddings.

### Gaps
- No benchmark found that runs a frontier agent over a statute corpus with lexical vs dense vs hybrid tools. Vals AI's Legal Research Bench v2 (updated 22 December 2026) is agentic and legal, but uses CourtListener and web search and does not vary the retriever; top score 66.83% all-pass — [Vals AI](https://www.vals.ai/benchmarks/legal_research)
- No Russian-language agentic or statute retrieval comparison found. Greek is an analogue only.
- The Greek agent used gpt-oss-120b, not a frontier model, so a frontier agent's recall on statutes is unknown.

## 3. How do results change with corpus size?

### Takeaway
Unranked grep degrades first: signs start around 10M tokens with a mid-size model and are severe at 200K-400K long documents. Ranked search (BM25 or dense) followed by local reading or grep stays roughly stable to 1M-10M documents. A corpus of 25-30M tokens sits just past the measured crossover, and far below the sizes where ranked search fails.

### Cited Findings
- "BM25 Wins at Scale" [P]: 28 nested tiers from 1,144 to 511,959 documents (1.7M to 601M tokens), 500 fixed questions, synthetic enterprise prose, agent and reader Qwen3.6-27B, budget of 80 LLM calls — [paper](https://arxiv.org/html/2607.26497)

| Documents | BM25 one-shot | Grep/read agent | Dense one-shot (Qwen3-0.6B) |
|---|---|---|---|
| 1,144 (1.7M tokens) | 74.7 | **77.4** | 58.1 |
| 6,980 | 70.1 | 69.9 | 51.0 |
| 21,614 | **64.9** | 62.6 | 44.2 |
| 131,876 | **55.2** | 50.9 | 36.0 |
| 511,959 (601M tokens) | **50.5** | 30.7 | 29.9 |

  - Curves cross at about 10M corpus tokens. Query cost: BM25 5.8K tokens; grep agent 226K at the smallest tier.
  - Key control, 150 questions, full scale: the same agent given a BM25 tool scores **69.4** with 5.79 calls and 101K tokens, vs 36.9 with 36.12 calls and 895K tokens on raw files, and 54.8 for one-shot BM25. No dense-tool agent was tested.
- DCI (grep only, Sonnet 4.6, 100 BCP questions) [P]: going from 100K to 200K documents raised tool calls from 38.5 to 86.9 and cut accuracy by 13.6 points; at 400K accuracy was 37.5% with 122.4 calls — [DCI](https://arxiv.org/html/2605.05242)
- DR-DCI (retriever pulls a few hundred documents into a workspace, then grep inside it; GPT-5.4 nano) [P]: 80% at 100K, 77% at 200K, 74% at 400K, 72% at 800K, 70% at 10M documents. Raw grep: 67, 66, 32, 29. BM25 snippet agent: 38, 48, 48, 53, 53. The pull backend barely mattered: BM25 80% vs dense 82% — [DR-DCI](https://arxiv.org/html/2606.14885)
- **Conflict** on BM25 stability at 1M documents. RISE reports its BM25-bounded method rising from 77% to 81% (GPT-5.4 mini) — [RISE](https://arxiv.org/html/2606.06880). RARG's run of the same method falls from 77% to 69%; the authors attribute this to longer distractor documents that cause accidental word matches — [RARG](https://arxiv.org/html/2607.24223)
- Dense also degrades with size: 10x more documents cut Qwen3-8B Recall@5 on BCP from 14.5% to 11.6%, while BM25 did not fall. The paper says the ranking of systems did not change — [BrowseComp-Plus](https://arxiv.org/html/2508.06600v1)
- **Counter-evidence** to "grep fails at scale": Codex with GPT-5 and only shell tools scored 88.5% on BCP at about 750M tokens, for $0.70 per question — [Coding Agents](https://arxiv.org/html/2603.20432). Model and harness strength therefore shift the crossover point.
- LlamaIndex [V], Gemini 3 Flash, only 5 questions per size: at 5 papers the file agent was better (correctness 8.4 vs 6.4) but slower (11.2 s vs 7.4 s); at 100 and 1,000 documents RAG was faster and slightly more correct (exact values only in images) — [LlamaIndex, 13 Jan 2026](https://www.llamaindex.ai/blog/did-filesystem-tools-kill-vector-search)

### Inferences
- Target corpus (150K fragments, 25-30M tokens) is about 2.5-3x the measured 10M crossover, about 25-30x smaller than BCP in tokens, and about 18x smaller than BCP in passages (2.77M). Raw grep with a frontier agent should work, but ranked search is the cheaper and safer first step.
- At this size retrieval infrastructure is not the constraint. Agent tokens and latency are. The decisive design choice is "ranked index + reading tools" vs "raw files only", more than BM25 vs dense.

### Gaps
- Nothing found that varies corpus size with statutes, or with short fragments of about 180 tokens. All scaling studies add unrelated distractors, whereas a legal corpus adds near-duplicates (amended versions, parallel provisions), which may be harder.
- Raw-grep scaling for a top model beyond BCP size was not measured.

## 4. What do practitioners report? (first-party sources)

### Takeaway
There is no single direction. Claude Code, Windsurf and Mintlify moved from embeddings to search-and-read agents; Cursor and GitHub Copilot kept or added semantic search next to grep, with small measured gains. Reasons for dropping embeddings were mostly stale indexes, privacy and simplicity, which weigh much less for a local, slowly changing statute corpus. Most of this evidence is about code.

### Cited Findings

| Date | Product | Change | Stated reason and numbers |
|---|---|---|---|
| 7 May 2025 | Claude Code (Anthropic) [V] | Dropped RAG with off-the-shelf Voyage embeddings for glob/grep | Agentic search "outperformed everything. By a lot", but the evidence was "just vibes, so internal vibes" plus some internal benchmarks. Index drifts out of sync, must live somewhere, security. Cost: latency and tokens — [Latent Space](https://www.latent.space/p/claude-code) |
| 14 May 2026 | Claude Code [V] | Confirms no index for large codebases | Indexes lag behind active teams. Admits it works best with enough starting context, and vague searches in very large codebases hit context limits — [Anthropic](https://claude.com/blog/how-claude-code-works-in-large-codebases-best-practices-and-where-to-start) |
| 16 Oct 2025 | Windsurf / Devin (Cognition) [V] | Trained SWE-grep, a fast grep/read subagent | Embeddings are inaccurate on multi-hop questions; plain agentic search is slow (10-20 serial turns vs 4) and fills context — [Cognition](https://cognition.com/blog/swe-grep) |
| 6 Nov 2025 | Cursor [V] | Keeps its own embedding model alongside grep | +12.5% average answer accuracy offline (6.5-23.5% by model); online code retention +0.3%, and +2.6% on codebases of 1,000+ files; the combination was best — [Cursor](https://cursor.com/blog/semsearch) |
| 23 Mar 2026 | Cursor [V] | Added a local n-gram index for regex search | Some queries only regex can answer; ripgrep can exceed 15 s in large monorepos; index is local for freshness, latency and privacy. Semantic index stays — [Cursor](https://cursor.com/blog/fast-regex-search) |
| 17 Mar 2026 | GitHub Copilot coding agent [V] | Added semantic code search | Useful when exact names are unknown; tasks finished in 2% less time with no quality change — [GitHub](https://blog.github.com/changelog/2026-03-17-copilot-coding-agent-works-faster-with-semantic-code-search/) |
| 24 Mar 2026 | Mintlify docs assistant (**prose**) [V] | Replaced top-K RAG with a virtual file system (grep, cat, ls) | Answers spanning several pages, or exact syntax outside the top K, were missed. Session start 46 s to 100 ms, but relative to a sandbox, not to RAG. Still runs on the Chroma database underneath. No answer-quality numbers — [Mintlify](https://www.mintlify.com/blog/how-we-built-a-virtual-filesystem-for-our-assistant) |
| 22 Dec 2025 | Vercel internal data agent [V] | 17 tools reduced to bash + SQL | 5/5 vs 4/5 success, 77 s vs 275 s, 61K vs 102K tokens. Only 5 queries; text-to-SQL, not prose — [Vercel](https://vercel.com/blog/we-removed-80-percent-of-our-agents-tools) |
| 26 Mar 2026 | Chroma Context-1 (**prose**: web, finance, legal, email) [V] | Search subagent with hybrid search + reranker, regex grep, read, prune | Hybrid was a design choice; no ablation against BM25-only or dense-only was published — [Chroma](https://trychroma.com/research/context-1) |

- LlamaIndex [V], 26 May 2026: grep suits hundreds to thousands of plain-text documents; recommends semantic index plus grep for enterprise documents — [LlamaIndex](https://www.llamaindex.ai/blog/is-grep-all-you-need-lexical-vs-sematic-search-for-agents)
- Oracle [V], 16 April 2026: grep agent 29.7% vs vector-database agent 87.1% on a "large corpus". The post does not give corpus size, does not clearly name the model (code defaults to gpt-4o-mini), and Oracle sells the database. Weak evidence — [Oracle on dev.to](https://dev.to/oracledevs/a-practical-guide-to-choosing-the-right-memory-substrate-for-your-ai-agents-33hj)

### Inferences
- The clearest measured product gain from embeddings (Cursor) is conditional on corpus size and small online. The clearest reason for dropping them (stale index) applies weakly to statutes, which change on known dates and can be re-indexed in batches.

### Gaps
- Boris Cherny's X post of about 1 February 2026 ("Early versions of Claude Code used RAG + a local vector db...") was seen only as a search-result excerpt; the page returned HTTP 402.
- OpenAI Codex: search results suggest it relies on ripgrep and declined a semantic-index request, but only through third-party articles. No first-party statement opened.
- Oracle's original blog returned HTTP 403; the dev.to copy from Oracle's account was read instead.
- No first-party report found from a legal product with A/B numbers on embeddings.

## 5. Long context instead of retrieval, for tens of millions of tokens

### Takeaway
Not viable as a direct replacement. Current frontier windows are about 1M tokens, so 25-30M does not fit. What works at this scale is an agent that treats the corpus as external data (files, Python variables) and reads selectively, which is itself a form of retrieval.

### Cited Findings
- Claude Opus 5.6 (released 21 December 2026): 1M-token window, $4 per million input tokens, $0.20 per million for cache reads — [Anthropic docs](https://platform.claude.com/docs/en/models/opus-5-6/overview)
- GPT-5 given a sampled 100K-token window scored 20.0% on BCP and 27.0 on Natural Questions, vs 88.5% and 56.0 for Codex searching files — [Coding Agents](https://arxiv.org/html/2603.20432) [P]
- Recursive Language Models [P], 1,000 BCP documents (6-11M tokens), gold documents guaranteed present, 150 questions, GPT-5: base model 0% (does not fit); summarisation agent 70.5%; agent + BM25 51.0% at $0.71; RLM 88.0-92.0% at $0.44-0.99; OpenCode with the corpus offloaded to a file 94.0%. Claude Code with Opus 4.1 and the corpus in a file: 84.0% at $2.03 — [RLM](https://arxiv.org/html/2512.24601)
- Even within the window, long input is not free: on 385K-token Oolong-Real, GPT-5 full context scored 22.45 at $0.77 vs 33.73 at $0.42 for Codex on files. On 188K-token LongBench they tie (61.0 vs 61.5) — [Coding Agents](https://arxiv.org/html/2603.20432)
- Research models claim more: MSA (4B, sparse attention) reports under 9% degradation from 16K to 100M tokens, self-reported, not a frontier model — seen in search excerpts only, not opened in full — [MSA](https://arxiv.org/abs/2603.23516) [V]

### Inferences
- Reading the whole target corpus once would need 25-30 windows and about $100-120 of uncached Opus 5.6 input per question (25-30M x $4/M). A search agent in the studies above costs roughly $0.1-1.2 per question on BCP, and $1.1-8.6 on the harder OfficeQA Pro.
- Long context is useful one level down: once the right law is found, load the whole law or chapter instead of isolated fragments. At a few queries a day the cost is negligible.

### Gaps
- No independent 2026 test found of a frontier model with a native window above 1M tokens on a corpus of tens of millions of tokens.
- The RLM BM25 baseline uses its own simple harness; how it would do with a tuned index is not known.

## 6. Which tool design measurably helps agents?

### Takeaway
Best-supported features: (1) a separate read-by-id tool, (2) ranked previews plus the ability to dig deeper or grep inside the candidate set, (3) context stored with each fragment (law, chapter, date), (4) reranking a deeper pool. Table-of-contents navigation helps as a layer after search but is weak and expensive on its own. Metadata filters are widely recommended, but I found no isolated measurement.

### Cited Findings

| Feature | Measured effect |
|---|---|
| Read-by-id tool | GPT-5 + late interaction on BCP: 79.52% to 87.59%, searches 19.31 to 13.27 [V] — [LightOn](https://huggingface.co/lightonai/Agent-ModernColBERT). GPT-4.1: 35.42% to 43.61% — [BCP](https://arxiv.org/html/2508.06600v1). Exception: over short passages it slightly hurt BM25, 0.572 to 0.542 — [Revisiting Text Ranking](https://arxiv.org/html/2602.21456v2) |
| Ranked previews shown to the agent | Top-20 preview 82%, shuffled preview 76%, no preview 72% — [DR-DCI](https://arxiv.org/html/2606.14885) |
| Grep across the retrieved set | 82% with, 40% without — [DR-DCI](https://arxiv.org/html/2606.14885) |
| Shell power (GPT-5.4 nano) | Dense snippet agent 45%, read + grep 61% ($0.036/question), full bash 73% ($0.102) — [DCI](https://arxiv.org/html/2605.05242) |
| Ranking depth | Surfaced recall 70.5% at depth 5, 86.2% at 100, 95.8% at 1000. But what the agent actually previews barely moves (70.5% to about 74%) — [Pi-Serini](https://arxiv.org/html/2605.10848) |
| Candidate pool size | 100, 1,000 or 10,000 per sub-query: accuracy flat within 1-3 points — [RISE](https://arxiv.org/html/2606.06880) |
| Results per call | k=5 to k=10: BM25 75.8% to 81.2%, dense 46.9% to 63.0% — [SAGE](https://arxiv.org/html/2602.05975). Opposite sign under a tight 10-call budget with full-page scraping: k=10 7.0%, k=5 9.7% — [SLIM](https://arxiv.org/html/2510.18939v2) |
| Snippet-then-read instead of full pages in results | o3 on live-web BrowseComp: 56% with 75.9 tool calls vs 55.7% with 456.7 calls for Search-o1 — [SLIM](https://arxiv.org/html/2510.18939v2) |
| Context header on each chunk (document, date, section title) | About +21% relative accuracy, 44% fewer tool calls, 44% lower cost, vector search [V] — [OfficeQA Pro](https://arxiv.org/html/2603.08655) |
| LLM-enriched index text for BM25 | Gemini-3.7-Flash 61.93% to 76.02%, searches 11.20 to 8.84; the enriched BM25 beat enriched dense (70.60%) — [Self-Index](https://arxiv.org/html/2609.19656) |
| Boolean operators in keyword search | 0.712 without, 0.736 with; a long tool description added almost nothing over syntax only (0.732) — [LogicalRAG](https://arxiv.org/html/2605.27123) |
| Generated table of contents per document | +1 to +4 points — [RISE](https://arxiv.org/html/2606.06880) |
| Folder structure vs one big file | 89% vs 83% without a retriever — [Coding Agents](https://arxiv.org/html/2603.20432) |
| Sending the agent's current reasoning with the query to the embedder, no retraining | +6.9 (Tongyi), +3.7 (gpt-oss-120b), +0.4 (GLM-4.7) points — [AgentIR](https://arxiv.org/html/2603.04384) |

**Table-of-contents and tree navigation: mixed**
- VecTree-RAG [P], 61 papers, 54 questions: vector routing + tree 0.925 accuracy at 128K tokens; without the tree 0.904 at 195K; tree only 0.811 at 490K. Confidence intervals overlap — [VecTree-RAG](https://arxiv.org/html/2607.23006v1)
- Corpus2Skill [P], 6,221 support articles, Sonnet 4.6: a browsable hierarchy gives F1 0.468 vs 0.381 for an agent with search tools at equal cost ($0.089). Averaged over ten datasets it only ties hybrid (0.350 vs 0.349) at far higher cost. Any update needs a full rebuild — [Corpus2Skill](https://arxiv.org/html/2604.14572v2)
- Beyond Top-K [P]: *removing* the outline tool raised accuracy from 58.8% to 66.7% (not significant, 51 questions) — [Beyond Top-K](https://arxiv.org/html/2608.06305)

**Recommendations without isolated measurements**
- Anthropic [V], 11 September 2025: search tools rather than list tools; concise/detailed response switch (72 vs 206 tokens in one example); pagination, filters and truncation with helpful messages; Claude Code caps tool responses at 25,000 tokens; readable identifiers instead of UUIDs improve precision (no figure given) — [Anthropic](https://www.anthropic.com/engineering/writing-tools-for-agents)
- OpenAI file search defaults [V]: 800-token chunks, 400 overlap, 10 results (maximum 50), attribute filters — [OpenAI docs](https://developers.openai.com/api/docs/guides/retrieval.md)

### Inferences
- A tool set for the target setting that follows from the evidence:
  1. `search(query, filters, limit, offset)` over a BM25 index with proper morphology for the language, returning about 10-20 ranked previews, each with law, chapter, article and version date.
  2. `read(id)`, able to return a whole article, neighbours or a whole chapter.
  3. `grep(pattern, scope)` for article numbers, exact terms and cross-references, limited to a law or to previous results.
  4. `outline(law)` as an optional helper, not the main entry point.
  5. A dense index as a second search tool, or a reranked union, justified mainly by the statute vocabulary-mismatch results. Test on own questions before keeping it.
- The order of work supported by effect sizes: good lexical index and read tool first, context headers second, reranking or dense third.
- Statute fragments already carry an official hierarchy, so headers and outlines cost nothing to generate and avoid the unverified-summary risk of LLM-built trees.

### Gaps
- No ablation found that isolates metadata filters, snippet length, or preview size for a frontier agent.
- No ablation found on following cross-references as an agent tool in law; only the one-shot citation-graph gain for Korean statutes (section 2).
- Several strongest tool-design numbers come from GPT-5.4 nano on 100 questions, so differences of a few points are within noise, and may be smaller for a top model.
- Everything above should be checked on a small set of own legal questions (for example 50-100 with known articles). No published result covers this exact setting.
