# End-to-end quality of legal assistants on frontier models with a legal knowledge base, and how to evaluate one (as of 27 December 2026)

Labels used in these notes: **[vendor]** = figure reported by a company about its own or a competing product; **[own tool]** = authors evaluate a system they built; **[snippet]** = seen only in a search summary, the source itself was not read; **[own calculation]** = computed for these notes. Unlabelled figures were read in the source text or tables. "All-pass" = share of answers that satisfy every item of the grading rubric.

## Independent evaluations of legal AI: accuracy, hallucination and citation-error rates without search, with web search and with a legal database

### Takeaway
The best systems of late 2026 give a fully complete and correctly sourced answer to roughly two of three hard US research questions, while the same class of model without tools managed under 9% in mid-2026. Access to the law removes most invented citations, but incomplete, over-cited or partly unsupported answers remain common. In a civil-law benchmark the strongest models with search come within 0.4 points of 10 of the score they get when handed the correct articles.

### Cited Findings

**Vals AI Legal Research Bench (LRB), the main independent agentic test (US law)**
- 413 open-ended questions by 15 attorneys, about 4 attorney-hours each, on average 6.2 sources and 9.4 yes/no rubric items; private validation and test splits; questions carry an "as of" date. Tools: web search, CourtListener, page parsing. An answer passes only if every rubric item is met and cited URLs check out — [LRB paper, 2026](https://arxiv.org/abs/2610.00609)
- With tools (models released Feb–Jun 2026), all-pass / weighted score: Claude Opus 4.8 42.9% / 85.4; GPT-5.5 40.0% / 83.4; Claude Sonnet 4.6 38.5% / 85.6; Gemini 3.1 Pro 20.8%; Kimi K2.6 15.5% — [LRB paper](https://arxiv.org/abs/2610.00609)
- Same models without tools: Opus 4.8 8.7%, GPT-5.5 6.8%, Sonnet 4.6 7.3%. Tools add on average 22.5 points of all-pass; every model with tools beat every model without — [LRB paper](https://arxiv.org/abs/2610.00609)
- Live leaderboard v2, updated 22 Dec 2026 (208 private questions): Astra for Law 66.83%, Gemini 4 Carbon 63.94%, Gemini 4 Neon 63.46%, Claude Opus 5 61.06%, Claude Opus 5.6 58.65%, GPT-6.3 Astra 58.17%, Claude Opus 5.5 57.21%, GLM 5.3 and Claude Sonnet 5.5 55.29%, Claude Fable 5.2 50.48%, GPT-6.1 Sol 44.23% — [Vals LRB v2](https://www.vals.ai/benchmarks/legal_research)
- v1 (15 Dec 2026) had Astra for Law at 58.17%, Gemini 4 Neon 56.25%, Gemini 4 Carbon 55.77%, Claude Opus 5 55.29%. v2 revised some questions and rubrics and let the agent read PDFs, so v1 and v2 numbers are not comparable — [Vals LRB v1 archive](https://www.vals.ai/benchmarks/legal_research_v1)
- By area on v2, averaged over models: health 66.7%, administrative/regulatory 58.6%, business 47.3%, civil litigation 41.1%, immigration 40.6% (11 questions), family 27.3% (22 questions) — [Vals LRB v2](https://www.vals.ai/benchmarks/legal_research)

**Vals Legal AI Report (VLAIR), legal research, October 2025: legal products vs ChatGPT vs lawyers**
- 200 US questions; Alexi, Counsel Stack, Midpage, ChatGPT with web search, and a lawyer baseline. Overall weighted score: AI 74–78%, lawyers 69%. Accuracy: legal products 78–81%, ChatGPT 80%, i.e. no accuracy gain from the dedicated products — [VLAIR Oct 2025](https://www.vals.ai/industry-reports/vlair-10-14-25)
- Legal products led on authoritativeness (quality of sources) by about 6 points: 76% vs 70% — [LawSites](https://www.lawnext.com/2025/10/vals-ais-latest-benchmark-finds-legal-and-general-ai-now-outperform-lawyers-in-legal-research-accuracy.html)
- On 14 multi-jurisdiction questions scores fell by 14 points on average — [VLAIR Oct 2025](https://www.vals.ai/industry-reports/vlair-10-14-25); contradicted by 11 points in [LawSites](https://www.lawnext.com/2025/10/vals-ais-latest-benchmark-finds-legal-and-general-ai-now-outperform-lawyers-in-legal-research-accuracy.html) (prefer the primary report)
- Vendors opted in; Thomson Reuters, LexisNexis and vLex did not take part — [LawSites](https://www.lawnext.com/2025/10/vals-ais-latest-benchmark-finds-legal-and-general-ai-now-outperform-lawyers-in-legal-research-accuracy.html)

**Stanford studies**
- "Hallucination-Free?" (tested spring 2024, GPT-4 generation; published 2025): 202 preregistered queries. Accurate: Lexis+ AI 65%, Westlaw AI-Assisted Research 42%, Ask Practical Law about 20%. Hallucination in 17–33% of answers despite dedicated databases. Incomplete answers 18% / 25% / 62% — [Magesh et al.](https://arxiv.org/abs/2405.20362)
- LaborBench follow-up (CSLAW '26, statutory unemployment-insurance questions across US states): Westlaw AI 58% accurate, Lexis+ AI 64% (recall only 0.29), standard RAG 70% in earlier work, the authors' statute-reading system STARA 83%, or 92% after the gold answers were corrected **[own tool]** — [Benchmarking Legal RAG](https://arxiv.org/abs/2603.03300)
- The answer key itself was wrong often: 135 of STARA's 181 apparent false positives (75%) were real provisions that government attorneys had missed — [Benchmarking Legal RAG](https://arxiv.org/abs/2603.03300)

**Civil-law and statute-based evaluations (closest to the target setting)**
- NitiBench+ (Thailand, Nov 2026): 500 held-out items from court decisions, 33 models, 0–10 bar-exam score by three LLM judges. Three conditions: from memory / with agentic search over the law in force / with the correct articles supplied — [NitiBench+](https://arxiv.org/abs/2611.03576)

| Model | Memory | Search | Correct articles given |
|---|---|---|---|
| Claude Fable 5.1 | 7.40 | 7.78 | 8.04 |
| Gemini 4 Carbon | 6.64 | 7.68 | 7.62 |
| Claude Fable 5.2 | 7.19 | 7.55 | 7.89 |
| GPT-6.1 Sol | 6.90 | 7.28 | 7.69 |
| Claude Opus 5.5 | 6.25 | 7.03 | 7.56 |
| Claude Sonnet 5.5 | 4.79 | 5.97 | 6.67 |
| DeepSeek V4.1 Flash | 3.79 | 6.39 | 6.38 |
| Claude Haiku 5.5 | 3.49 | 4.62 | 5.36 |

- Same study, citations with search: non-existent citations 0.0% for all frontier models (small models that never called the tool: 19–24%). But citation F1 is only 0.48–0.66: recall 0.69–0.88, precision 0.36–0.61. Example: Fable 5.1 recall 0.88, precision 0.39; GPT-6.1 Sol recall 0.80, precision 0.61 — [NitiBench+](https://arxiv.org/abs/2611.03576)
- Even with correct articles supplied, the verdict matched the court in 72–92% of items for proprietary models and 39–79% for open ones — [NitiBench+](https://arxiv.org/abs/2611.03576)
- German statutes (TUM, ICAIL 2026), 312 expert-validated questions; share of answers with a perfect outcome. RAG fetched whole sections (§) in the version valid at the date of the facts — [German statutory QA](https://arxiv.org/abs/2605.23497v2)

| Question group | Model | No search | Statute RAG (table of contents / embeddings) | Web search |
|---|---|---|---|---|
| Law changed after training | GPT-5.1 | 40.0 | 83.5 / 83.5 | 47.0 |
| Law changed after training | Claude Sonnet 3.7 | 24.4 | 83.5 / 87.0 | 63.5 |
| Old version applies | GPT-5.2 | 49.6 | 72.6 / 72.6 | 46.9 |
| Old version applies | Claude Opus 4.5 | 35.4 | 81.4 / 78.8 | 63.7 |
| Several provisions needed | GPT-5.2 | 42.9 | 61.9 / 57.1 | 39.3 |
| Several provisions needed | Claude Opus 4.5 | 26.2 | 78.6 / 73.8 | 64.3 |

- A correct outcome hides a weaker basis: Opus 4.5 on multi-provision questions had 78.6% perfect outcomes but only 34.5% perfect legal basis and 36.9% perfect reasoning — [German statutory QA](https://arxiv.org/abs/2605.23497v2)
- Luxembourg (GDPR in English, civil code in French), 317 questions, share of answers with at least one unsupported claim: BM25 + GPT-5 20.1% / 8.3%; embeddings + GPT-5 36.2% / 22.0%. At claim level only 1.5% / 1.2% for BM25 + GPT-5. On 142 lawyer-written questions the answer-level rate rose to 22.5% / 33.8% — [ClaimRAG-LAW follow-up](https://arxiv.org/abs/2608.14210)

**Other hallucination measurements**
- HalluHard, legal part (US case law, three-turn dialogue), share of hallucinated claims: GPT-5 52.8%; GPT-5.2 thinking 33.5% without and 35.6% with web search; Claude Opus 4.5 44.8% without and 33.0% with web search — [HalluHard, 2026](https://arxiv.org/abs/2602.01031)
- LexAgentHallu (China, 3,414 items, strict 27-class scheme): even the best setup (Gemini 3.1 Pro) had at least one hallucination of some class in 89.0% of runs; among runs with a correct final answer 68% contained a substantive legal error — [LexAgentHallu](https://arxiv.org/abs/2609.09754)
- Web search can hurt. GPT-5.4 on dispute-resolution tasks: contract timelines 64.3 without search, 80.0 with web; misconduct timelines 84.8 without, 41.0 with web, 48.4 with RAG (large standard deviations, 27–29 points on the latter two) — [Dispute-resolution benchmark](https://arxiv.org/abs/2612.23283)
- Agentic search helped mainly on recent law: 58% to 96% on 50 recent-law questions, but only +0.7 points on 594 bar-exam items **[own tool]** — [L-MARS](https://arxiv.org/abs/2509.00761)

**Closed-book and vendor benchmarks**
- LEXam (Swiss and other law exams, no search): 2,841 open questions; judge score GPT-5 70.2, Claude Sonnet 4.5 62.8, Claude 3.7 Sonnet 62.9 — [LEXam](https://arxiv.org/abs/2505.12864)
- Harvey Legal Agent Benchmark (matter work, not statute Q&A), May 2026 all-pass: Claude Opus 4.7 7.1%, Sonnet 4.6 5.4%, GPT-5.5 2.1% **[vendor]** — [Harvey](https://www.harvey.ai/blog/legal-agent-benchmark-initial-results). In LAB 2.0 (Dec 2026) leading models fully complete work less than 25% of the time **[vendor]** — [Harvey LAB 2.0](https://www.harvey.ai/blog/introducing-legal-agent-benchmark-2-0)
- Legal RAG Bench (100 expert questions, Australian criminal law, one search per question): Gemini 3.1 Pro with the vendor's embedder 95% correct, with OpenAI's embedder 77%; GPT-5.2 93% vs 76% **[vendor]** (Isaacus tested its own embedder) — [Legal RAG Bench](https://arxiv.org/abs/2603.01710)

**Russian law (both tests are without search)**
- Lexometrica, Nov 2026: 30 unpublished cases, score 0–1: Claude Fable 5.2 0.860 [0.83–0.89], Gemini 4 Carbon 0.850, Claude Opus 5.5 0.816, GPT-6.2 Astra 0.795, GigaChat 3.5 Ultra 0.604, YandexGPT 5.1 Pro 0.299. The two judge models also appear in the ranking — [Lexometrica](https://lexometrica.com/bench/)
- Property-management benchmark: 123 real practitioner questions, single run, preliminary: GPT-5.6 Sol 52.7%, DeepSeek V4.1 Flash 49.1%, GigaChat-3-Ultra 44.9%, YandexGPT-5.1 21.6%; the author concludes none is ready for production without retrieval — [ru-prop-management-eval](https://github.com/toplenboren/ru-prop-management-eval)

### Inferences
- For a frontier model with a good statute base, invented article numbers are close to a solved problem. The open problems are completeness (all required norms), applying them correctly, the right version, and small unsupported statements inside otherwise good answers.
- A base of statutes that knows versions beats open web search for statute questions: in the German study web search trailed statute RAG by about 10–37 points in the rows above, and for GPT-5.2 it was no better than no search [own calculation from the table].
- Hallucination rates across studies are not comparable. A 1.5% claim-level rate and a 20% answer-level rate describe the same system; strict multi-class schemes reach about 90%.
- Leaderboard order depends on the task: Claude Fable 5.2 is near the top in the Thai and Russian tests but behind Opus 5 and Opus 5.6 in the US agentic test. Do not pick a model from one benchmark.

### Gaps
- No 2026 study was found that runs the same frontier model with (a) web only and (b) a dedicated commercial legal database. VLAIR and the German study are the nearest substitutes; NitiBench+ has no web condition.
- No end-to-end evaluation with retrieval was found for Russian law.
- No benchmark covering federal, regional and municipal law together, or questions about municipal acts, was found. LRB's multi-jurisdiction results and the 14 VLAIR questions are only indirect evidence.
- 2026 results for BigLaw Bench were not found. Harvey LAB 2.0 detail is mostly in charts and was not extracted; Harvey and LawSites pages were read through an extraction tool, not verbatim.

## Where errors come from: missing norm, misreading, outdated text, missed exception, wrong citation

### Takeaway
No study measures shares for exactly these five causes. Where search is weak or single-shot, most errors are missed provisions; with frontier models that search repeatedly, most remaining loss is in reasoning. Outdated text is a separate failure that citation metrics barely detect.

### Cited Findings

**Measured shares**

| Study and system | Missed or wrong source | Reasoning or misreading | Other |
|---|---|---|---|
| Stanford 2024, Lexis+ AI (hallucinated answers; categories overlap) | naive retrieval 47%, inapplicable authority 38% | 28% | agreeing with a false premise 6% |
| Stanford 2024, Westlaw AI | 20%, 23% | 61% | 0% |
| Stanford 2024, Ask Practical Law | 34%, 34% | 49% | 3% |
| STARA 2026 (after gold corrected; 115 true errors) | 69 (60%) missed provisions | 44 (38%) | 2 (2%) system errors |

Sources: [Stanford 2024](https://arxiv.org/abs/2405.20362); [Benchmarking Legal RAG](https://arxiv.org/abs/2603.03300), percentages for STARA are [own calculation].

- STARA's misses were "primarily retrieval rather than reasoning"; 24 of 69 came from two questions, and some norms sat in regulations outside the statute-only collection — [Benchmarking Legal RAG](https://arxiv.org/abs/2603.03300)
- STARA's reasoning errors included treating expired but still printed provisions as live, confusing related concepts, and misreading statutory exceptions (no count per type) — [Benchmarking Legal RAG](https://arxiv.org/abs/2603.03300)

**Incompleteness**
- In LRB, 29.5% of questions missed at least one highest-value criterion (about 41% of failures). A further 4.3% of runs met every content criterion but failed the source check — [LRB paper](https://arxiv.org/abs/2610.00609)
- Each extra rubric item multiplies the odds of a full pass by 0.89, each extra required source by 0.93. Questions with up to 6 criteria pass 41.8% of the time, those with 13 or more 15.2% — [LRB paper](https://arxiv.org/abs/2610.00609)
- Reconciling several or conflicting authorities is the hardest type: 20.4% vs 29.9% for other questions in the paper — [LRB paper](https://arxiv.org/abs/2610.00609). On v2, 39.5% vs 47.7% overall; statutory interpretation 45.5%, temporal validity 43.6% — [Vals LRB v2](https://www.vals.ai/benchmarks/legal_research)

**Retrieval or reasoning?**
- Reasoning dominates for strong agents: the top five models on NitiBench+ lose at most 0.4 of 10 points compared with being given the correct articles — [NitiBench+](https://arxiv.org/abs/2611.03576)
- Contradicted by a single-search setup, where changing the embedder moved correctness by about 17–20 points and the authors call retrieval the main driver **[vendor]** — [Legal RAG Bench](https://arxiv.org/abs/2603.01710)
- Having the text is not enough: with retrieval, a small model (Qwen2.5-7B, 27 questions, preliminary) had the right provision in the top 5 for 81.5% of questions but cited it exactly in 44%; widening to 10 results lowered this to 37% — [Ontario tenancy study](https://arxiv.org/abs/2606.20359)

**Outdated or wrong version**
- Up to 67% of Thai decisions (156,650 checked) cite law that has since changed. Giving the current text instead of the text in force costs 0.25 points on amended items, 0.45 where the rule itself changed, 0.79 where the repealed law is missing. Citation F1 moves only 0.04, so citation metrics do not reveal the error — [NitiBench+](https://arxiv.org/abs/2611.03576)
- Models prefer newer law: over 70% correct on new-law cases, below 25% on old-law cases; 69–94% of errors apply the newer law to an older case, at most 14% the reverse (51,956 Chinese judgments, 9 models) — [TALD-Bench](https://arxiv.org/abs/2608.14610)
- French tax questions about past years, 11 models: correct from memory 3.0%, with a current-text-only base 2.7%, with a multi-version base 98.3%. Caveat: questions were chosen so that current text lacks the answer — [FiscalQA Pro](https://arxiv.org/abs/2608.09393)
- German web-search answers showed a significant bias toward recent law (0.20–0.24 points) — [German statutory QA](https://arxiv.org/abs/2605.23497v2)

**Exceptions, hierarchy, citations**
- LexAgentHallu has separate classes for omitted exceptions, wrong norm hierarchy, wrong granularity and citation that does not match content. Hierarchy errors and doctrinal confusion strongly co-occur (lift 7.07) — [LexAgentHallu](https://arxiv.org/abs/2609.09754)
- Web search cuts fake references much more than unsupported content. In research-paper questions, reference failures fell from 38.6% to 7.0% (Opus 4.5) and 28.1% to 6.4% (GPT-5.2), while content not backed by the source fell only from 83.9% to 29.5% and from 73.8% to 51.6% — [HalluHard](https://arxiv.org/abs/2602.01031)
- A Ukrainian study found all 54 citations flagged as invented against a thin index were real articles. With a dense index 98.9–99.9% of citations exist, and the remaining problem is right article, wrong proposition, or article no longer valid — [Existence checking study](https://arxiv.org/abs/2606.00898)

### Inferences
- For the target assistant, the expected order of residual errors is: one of several required norms not found or not mentioned; norm found but misapplied, including a missed exception; wrong version or a text missing from the base; statement not supported by the cited article; and last, non-existent article. This ranking is a judgement from the studies above, not a measured result.
- Regional and municipal questions resemble the documented weak spots (several authorities, sources outside the collection), so gaps in coverage of those levels probably matter more than ranking quality.
- "Not in the base" and "does not exist" must be separate messages.

### Gaps
- No measured share was found for missed exceptions. LexAgentHallu gives per-class shares only in figures that could not be read as numbers; STARA mentions exceptions without a count.
- No study was found that measures errors from conflict between levels of statute (federal vs regional vs municipal).

## Which techniques measurably reduce errors

### Takeaway
Best supported are access to the law through tools and use of the version valid on the relevant date. Mechanical citation checks reliably stop invalid references but do not make the reasoning right; second passes have mixed results, and asking for facts or abstaining works poorly unless tested in both directions.

### Cited Findings

| Technique | Evidence for | Evidence against or limits |
|---|---|---|
| Tools and a legal base | +22.5 points all-pass on average ([LRB](https://arxiv.org/abs/2610.00609)); German statutes 40.0% to 83.5% for GPT-5.1 on new law ([TUM](https://arxiv.org/abs/2605.23497v2)) | Small gain for strong models on stable law: Fable 5.1 +0.38 of 10 ([NitiBench+](https://arxiv.org/abs/2611.03576)) |
| Version by date | 2.7% to 98.3% on past-year tax questions, by design of the set ([FiscalQA Pro](https://arxiv.org/abs/2608.09393)); explicit date hints help ([TALD-Bench](https://arxiv.org/abs/2608.14610)); removing the date filter caused a "substantial drop", no figure given ([TUM](https://arxiv.org/abs/2605.23497v2)) | Matters only where the rule itself changed: about 0 effect when only the wording changed ([NitiBench+](https://arxiv.org/abs/2611.03576)) |
| Multi-step search | Open models that search most gain most: DeepSeek V4.1 Flash, 17.9 calls, +2.60 ([NitiBench+](https://arxiv.org/abs/2611.03576)) | Number of calls does not predict rank: Opus 4.8 led with the fewest turns (11.7); Kimi K2.6 made 112 calls and scored 15.5% ([LRB](https://arxiv.org/abs/2610.00609)) |
| Second pass | Harvey: verify-and-revise associated with +1.5 points of all-pass, drafting without review with −1.2 **[vendor]**, correlational ([Harvey](https://www.harvey.ai/blog/legal-agent-benchmark-initial-results)); Japanese bar exam 68.3 to 76.3 of 175 points, GPT-4.1 ([study](https://arxiv.org/abs/2601.03144)) | LawThinker, with a built-in checking stage, did not lower substantive errors: 0.900 vs 0.903 for GPT-5.4 ([LexAgentHallu](https://arxiv.org/abs/2609.09754)) |

**Reading the whole article**
- No clean test with a frontier model was found. LRB's authors attribute success to "stronger agents reading and verifying authority rather than repeatedly issuing searches" — [LRB paper](https://arxiv.org/abs/2610.00609)
- Nearest direct test (104 questions, nine jurisdictions, 12B model): whole referenced section 78.9% correct, naive chunks 55.8%, chunks with their heading path and route-specific prompts 91.4% **[own tool]**. The 12.5-point lead of the last over whole sections was not significant after correction (p = 0.064), so whole text clearly beats bare fragments but is not proven best — [Applied Sciences 2026](https://www.mdpi.com/2076-3417/16/21/10617)
- Splitting at section boundaries instead of fixed length raised Recall@5 from 0.557 to 0.804 and from 0.158 to 0.259 on two Indian codes (a search metric, not answer quality) **[own tool]** — [StrucChunk](https://arxiv.org/abs/2610.26313)
- Following explicit references between act, decree, rule and technical standard gave only small search gains: Recall@10 53.77 to 54.70 with BGE-M3, 48.70 to 53.26 with Qwen3-Embedding (Korean fire-safety law) **[own tool]** — [SearchFireSafety](https://arxiv.org/abs/2604.06173)

**Verifying citations, quotations and claims**
- Citation gate on vs off: valid citations 98.3% vs 12.3%, hallucination 0.0% vs 18.6%, false refusals 1.8% (150 housing-law questions) **[own tool]**. Caution: the metric is defined by the same validator and only 0.9% of answers were regenerated, so the gain mostly shows the gate works as a filter — [CiteGuard-RAG](https://arxiv.org/abs/2609.15830)
- Drafter plus separate critic: 70.8% strict accuracy (all citations must resolve) vs 59.5% for one structured prompt, on 185 items; the lead shrinks to 3.2–6.5 points on other models **[own tool]**. The gain did not come from rewriting: 98.6% of runs were accepted at once and none was rewritten into a pass; an aggressive rewrite rule cut the score to 48.1% — [GANDR](https://arxiv.org/abs/2609.10293)
- The critic's per-claim flags agreed with two law-trained annotators at precision 0.80, recall 0.88 (148 claims) — [GANDR](https://arxiv.org/abs/2609.10293)
- With the full decision in view, models label claims as supported, refuted or not found with 0.81–0.97 accuracy. Missing support is harder to notice than contradiction: false "supported" rates of 3.7–48.8% on not-found claims — [PARCEL, ICAIL 2026](https://arxiv.org/abs/2610.10971)
- Agents auditing US briefs: GPT-5 found 100% of non-existent cases, 95.2% of misquotes, 83.2% of misrepresented content, 52.8% of wrong page references, at only 40.8% precision. Claude Code with Opus 4.8 had 76.1% precision and 62.8% recall — [Who Checks the Citations?](https://arxiv.org/abs/2606.21155)
- Real citations missing from the database were wrongly flagged as fake in 25.0% of cases by GPT-5 and 65.9% by Gemini 2.5 Flash — [Who Checks the Citations?](https://arxiv.org/abs/2606.21155)
- An amendment record can mislead a checker. With links missing from the record, Gemini 3.1 Pro caught 1 of 24 replaced citations instead of 23, GPT-5.5 9 instead of 23. A warning that the record may be incomplete restored 22 and 23 — [LLM judges and currency](https://arxiv.org/abs/2611.01311)

**Asking for missing facts**
- 202 items, 10 models: the median model flagged 44% of the missing facts; the best, GPT-5.2, 66.6%. But GPT-5.2 also claimed something was missing in 72.4% of complete questions, Claude Opus 4.7 in 53.4%. DeepSeek V4 Pro silently answered 63.9% of deficient queries (authors include Thomson Reuters staff) — [InsufficiencyBench](https://arxiv.org/abs/2608.20220)
- Missing governing text is noticed most (recall 0.64), parties and status rarely (0.26), procedural stage almost never (0.09) — [InsufficiencyBench](https://arxiv.org/abs/2608.20220)
- Across factual variants of the same consultation, worst-variant reliability is at least 40% below the average; a method that asks before advising improves results (size of gain not extracted) **[own tool]** — [LawBranch](https://arxiv.org/abs/2612.33931)

**Abstaining**
- When a needed linked document was withheld, GPT-4o correctly declined in 72.1% of cases, Qwen3-32B in 54.4%, a 14B Korean model in 43.0% — [SearchFireSafety](https://arxiv.org/abs/2604.06173)
- False-premise questions: BM25 + GPT-5 gave unsupported claims in 30.8% (GDPR) and 32.3% (civil code) of answers, vs 15.6% and 30.8% for ordinary lawyer-written questions — [ClaimRAG-LAW follow-up](https://arxiv.org/abs/2608.14210)

### Inferences
- Recommended order for the target assistant: (1) base with validity dates and whole articles including notes and exceptions; (2) instructions to search in several wordings, follow references, and read the article before citing it; (3) deterministic checks that each cited article is in the base, valid on the date, was actually opened, and that quotations match verbatim; (4) a separate check of each claim against the cited text that flags problems rather than rewriting the answer automatically.
- Step 3 is cheap and reliable for its narrow purpose. It should not be reported as "correctness".
- Ask for a fact only when it changes the outcome; otherwise answer by branches ("if A, then…; if B, then…"). This is a design suggestion; the over-asking figures show why a plain "ask if unsure" instruction is risky.
- The tool should state its coverage and update date in every result, because models over-trust an incomplete record.

### Gaps
- No whole-article vs fragment ablation with a 2026 frontier model that can search repeatedly was found.
- No study isolating verbatim quotation checking as the only change was found.
- No measured accuracy gain from clarifying questions in a statute assistant was found.
- LegalMALR and Legal-R1 report gains from multi-step over single search, but their end-answer figures were not extracted: [LegalMALR](https://arxiv.org/abs/2601.17692), [Legal-R1](https://arxiv.org/abs/2610.18611).

## How to evaluate a small private system

### Takeaway
Use about 100–200 real, mostly lay-worded questions with lawyer-checked yes/no criteria, compare versions on the same questions, and score completeness, support and abstention separately from search. With 100 questions an observed 80% means roughly 71–87%, and only differences of about 12 points or more are reliably detectable.

### Cited Findings

**Standard metrics**

| Metric | What it answers | Use in the sources |
|---|---|---|
| Recall@k, nDCG | Did search bring up the required norms? | [SearchFireSafety](https://arxiv.org/abs/2604.06173), [StrucChunk](https://arxiv.org/abs/2610.26313) |
| Citation precision, recall, F1 | Does the answer cite the required norms, and only them? | [NitiBench+](https://arxiv.org/abs/2611.03576) |
| All-pass and weighted rubric score | Is the answer complete and correct? | [LRB](https://arxiv.org/abs/2610.00609) |
| Groundedness (share of supported claims; share of answers with any unsupported claim) | Does the cited text back each statement? | [ClaimRAG-LAW follow-up](https://arxiv.org/abs/2608.14210) |
| Separate marks for outcome, reasoning, legal basis, version | Was it right for the right reason and date? | [TUM](https://arxiv.org/abs/2605.23497v2) |
| Correct refusal, false refusal, false answer | Does it decline when it should, and only then? | [CiteGuard-RAG](https://arxiv.org/abs/2609.15830) |

- Citation recall matters more than precision: regression weights 0.29 vs 0.10; answers with citation F1 of at least 0.75 score 2.3 points higher than answers with none. Yet citations explain only 13% of score differences, so they cannot replace grading the answer — [NitiBench+](https://arxiv.org/abs/2611.03576)
- A position paper lists what a cited authority must satisfy: it exists, applies in the jurisdiction, is current at the date, has the status claimed, and supports the proposition. It counts narrowing, asking, warning, correcting a false premise and abstaining as valid answers — [Legal warrant](https://arxiv.org/abs/2609.17546)

**Make-up of the question set**
- Precedents for size: Stanford used 202 queries, 39.6% general, 34.7% jurisdiction- or time-specific, 10.9% false-premise, 14.9% factual recall — [Stanford 2024](https://arxiv.org/abs/2405.20362). TUM used 115 post-cutoff, 113 old-version and 84 multi-provision questions — [TUM](https://arxiv.org/abs/2605.23497v2)
- Synthetic questions understate errors: BM25 + GPT-5 on the civil code went from 8.3% bad answers on the full set to 33.8% on lawyer-written questions — [ClaimRAG-LAW follow-up](https://arxiv.org/abs/2608.14210)
- Lay wording differs from legal wording, and rewriting is a poor substitute: Llama-3 trained on real lay queries reached micro-F1 32.4 on lay questions, on court texts 20.0, on court texts rewritten by an LLM into lay style 19.2 (India, statute identification, small models) — [ILSIC](https://arxiv.org/abs/2602.00881)
- Lawyers' answer keys are incomplete (see 75% above), so a "wrong" extra norm should be checked before it is counted — [Benchmarking Legal RAG](https://arxiv.org/abs/2603.03300)
- Keys go stale: 2.3% of citations in a 2024 Thai benchmark were outdated two years later — [NitiBench+](https://arxiv.org/abs/2611.03576)
- LRB keeps validation and test questions private and publishes only 5 — [LRB paper](https://arxiv.org/abs/2610.00609)

**LLM judges in law**
- Good with item-level rubrics: on 341 items attorneys agreed with each other 83.4% (κ 0.64); GPT-5.4 agreed with attorneys 87.4% (κ 0.72). On the all-pass verdict 86.7% for the judge vs 87.9% between humans. No leniency toward the judge's own model family was found — [LRB paper](https://arxiv.org/abs/2610.00609)
- Weaker on legal basis than on outcome: Gemini 3 Flash vs expert, κ 0.86 for outcome, 0.55 for legal basis (192 answers) — [TUM](https://arxiv.org/abs/2605.23497v2)
- Poor without a rubric: a generic correctness judge correlated 0.02–0.08 with legal experts. With a sample solution and marking scheme GPT-5's agreement on German exams rose from 0.31/0.58 to 0.60/0.91, though GPT-5.1 got worse — [SoK on grading legal answers](https://arxiv.org/abs/2610.19992)
- Judges can be fooled or lenient: LLMs gave 85–90 of 100 to three model-written Polish rulings that the examination committee failed at 8–37; instructions hidden in answers worked in 56.9% of attacks — [SoK](https://arxiv.org/abs/2610.19992)
- Where the marking rule did not say what a missing statutory citation costs, 22 of 26 LLM judges gave 6–8 of 10 and a minority human examiner 1–2 — [Thai judge study](https://arxiv.org/abs/2605.25652)
- Holistic scores need more care: on LEXam three experts and the judge correlated at 0.70, with a mean gap of 1.95 of 10 points (50 answers) — [LEXam](https://arxiv.org/abs/2505.12864)
- Advice from the review: calibrate on blind human grades, keep calibration and test data apart, recalibrate when the judge model changes, and have a human see disputed cases — [SoK](https://arxiv.org/abs/2610.19992)

**Statistical error**

Wilson 95% intervals and smallest detectable paired difference [own calculation]:

| Questions | Observed 80% means | Observed 90% means | Zero errors seen: true rate still up to | Detectable difference, same questions |
|---|---|---|---|---|
| 50 | 67–89% | 79–96% | 5.8% | 17 points |
| 100 | 71–87% | 83–94% | 3.0% | 12 points |
| 200 | 74–85% | 85–93% | 1.5% | 9 points |

(Third data column: one-sided 95% bound. Last column: 80% power, 5% significance, versions disagree on 20% of questions; with 30% disagreement 21 / 15 / 11 points.)

- Even 413 paired questions separated only 2 of 12 neighbouring models; 42.9% vs 40.0% was not significant (p = 0.17) — [LRB paper](https://arxiv.org/abs/2610.00609)
- Guidance: report standard errors, compare on the same questions, cluster related questions (errors can be up to 3 times larger), and sample several answers. In one example with 198 questions the detectable difference fell from 13.2 to 7.5 points when answers per question rose from 1 to 10. The author recommends at least 1,000 questions for new general benchmarks — [Adding Error Bars to Evals](https://arxiv.org/abs/2411.00640)
- Rubric items within one question are correlated (0.40), so 100 questions with 9 items are not 900 independent observations — [LRB paper](https://arxiv.org/abs/2610.00609)

### Inferences
**Suggested set for one private user (a proposal, not a published standard)**
- Start with 100 questions, grow to 200. Split in half: a working set for tuning, and a closed set run only before accepting a major change.
- Mostly real questions in the user's own everyday words. Do not write them from the article text, which leaks its wording.
- Overlapping quotas: 30–40% need two or more norms, including norms from different levels; 10–15% unanswerable from the base (missing municipal act, other region); about 10% false premise; about 10% missing a decisive fact, each paired with a complete twin to catch over-asking; 10–15% depend on a date or old version.
- For each question record: date, territory, required norms, acceptable extra norms, 3–8 yes/no criteria, exceptions as their own criterion, and the expected behaviour (answer, ask, decline).
- Have a lawyer check the key at least for required norms and exceptions, and recheck it after each update of the base.

**Suggested scorecard**
1. Required norms found by search, and required norms actually opened in full.
2. Citation recall first, then precision; share of cited articles valid on the date.
3. All-pass share, plus the weighted score as a finer signal.
4. Share of answers with any unsupported claim.
5. Correct refusals, false refusals, unnecessary questions.
6. A cause label for each failure: not in base, not found, found but not opened, misread, exception missed, wrong version, wrong citation.

**Procedure**
- Compare versions on the same questions with McNemar's test. With few disagreements the split must be lopsided: 6:0, 8:1, 10:2 or 15:5 reach 5% significance [own calculation].
- Run each question about three times to see instability; count questions, not runs, as the sample.
- Let code check citations, dates and quotations. Use an LLM judge only for the yes/no criteria, and have a person grade about 50 answers blind to measure the judge's error.
- At this scale, reading every failure is worth more than comparing averages a few points apart.

### Gaps
- No published standard for the size or make-up of a private legal test set was found; the quotas above are a proposal.
- No study of LLM judge reliability on Russian-language legal answers with search was found.
- Other judge studies were not used for conclusions: BenGER (German) reports κ 0.60 between judge and humans — [BenGER](https://arxiv.org/abs/2605.28183); SLED reports κ 0.33–0.61 depending on the judge **[snippet]** — [SLED](https://arxiv.org/abs/2612.00337).
