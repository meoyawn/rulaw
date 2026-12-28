# rulaw

A local knowledge base of Russian law for AI assistants: 10,473 official documents kept current by one command, with retrieval that is measured, not assumed.

[Инструкция на русском](README.ru.md) · [Design decisions](DECISIONS.md) (Russian) · [Research report](reports/Базы%20знаний%20по%20праву%202026.md) (Russian)

An assistant answering a legal question needs the rule that is in force today, at the right level: federal, regional or city. rulaw collects those texts from official state, court and city sites, keeps them as Markdown in git, and gives the assistant search and exact lookup. It runs on a laptop, with no server and no paid API.

```mermaid
flowchart TB
  S[Official sites] -->|rulaw-build fetch| L[laws/<br>10,473 Markdown files in git]
  L -->|rulaw-build index| D[(SQLite<br>FTS5 + vec1<br>24 codes)]
  D -->|rulaw search, get, toc| A[AI assistant]
  L -->|grep, read| A
```

## What the measurements showed

**1. Rewriting the question matters more than the type of index.** 119 everyday questions about randomly chosen articles, 27,136 fragments. The queries were rewritten in legal language by a model that saw only the question.

| Search | Right article first | In the first 8 |
|---|---:|---:|
| Words (BM25), question as asked | 20 | 53 |
| Words, one rewritten query | 97 | 114 |
| Embeddings, question as asked | 73 | 111 |
| Embeddings, rewritten question | 105 | 119 |
| Words and embeddings, rewritten, fused equally (RRF) | 94 | 117 |
| 100 fragments by words, reordered by embeddings | 106 | 119 |
| **Assistant searching by itself, words only** | **115** | **118** (among the 3 it named) |

The assistant (Claude Opus 5.6) needed 1.9 queries per question on average. This base was built for the experiment and is not in the repository; the [notes](research_notes/Базы%20знаний%20по%20праву%202026/own_measurements.md) (Russian) describe it. Equal-weight fusion, the usual default, made the first place worse than embeddings alone.

**2. Scale hurts, and local rules suffer first.** The same questions over the whole folder, 538,428 fragments, words only. One question was dropped because its law had been repealed.

| Search over everything | First | First 3 | First 8 | of |
|---|---:|---:|---:|---:|
| Question as asked | 8 | 12 | 22 | 118 |
| One rewritten query | 76 | 95 | 102 | 118 |
| One rewritten query, each level searched separately | 79 | 98 | 107 | 118 |

Federal texts crowd out city rules: Kazan has 12 of 19 in the first 8, and 15 of 19 when its level is searched separately. `go run ./eval/corpus` reproduces this table in about a minute and a half, without a model.

**3. Hybrid search over the 24 codes.** 50 everyday questions, weights tuned on 20 and checked on the other 30.

| Search | First | First 3 | First 8 | First 8, held-out 30 |
|---|---:|---:|---:|---:|
| Words | 6 | 8 | 15 | 10 |
| Embeddings | 34 | 45 | 49 | 29 |
| Hybrid (default) | 32 | 45 | 48 | 28 |

Embeddings cover only the codes so far. The rest, about 515,000 fragments at 2.9 per second, would take about two days on this laptop, and on the smaller base they could fix one question out of 119. The second table is the reason to revisit that: reordering the best fragments by meaning comes next.

## How it is built

- **Knows when a text is stale.** Official consolidated texts lag behind by weeks or months. Every update compares them with the official lists of new acts, saves the missing amendment as text in the same folder tree and puts a warning in the header of the outdated text. On 29 December 2026, a day after about 80 amending laws came out at once, 183 documents carry one.
- **Fails closed.** Without a complete official list no act of that kind is touched, and a text that suddenly lost 40% of its length does not replace the old one. Otherwise a bad reply from a server would quietly delete laws.
- **Copes with real sources.** The state portal drops up to half of requests; the state bank fails on far pages, so it is read year by year. Text is always preferred to a scan, and macOS OCR is the last resort. See [`internal/sources`](internal/sources).
- **Splits by structure.** Articles are cut along their own parts, and each fragment carries its code, chapter and title. Article 158¹ is indexed as 158.1, not 1581. See [`internal/act`](internal/act).
- **Searches vectors inside SQLite.** [vec1](https://sqlite.org/vec1), the extension by the SQLite authors, compares one bit per number and then ranks 1,600 candidates exactly. On 24,328 fragments that takes 13 ms instead of 120 for a full scan and returns 99.9% of the same top 200. The scores on the 50 questions above did not change. See [`internal/vec1`](internal/vec1).
- **Runs the model in-process.** Giga-Embeddings 3B goes through `llama.cpp` and cgo on the GPU. A semantic search takes about 1 s including loading the model, then frees the memory. See [`internal/embed`](internal/embed).
- **Recomputes only what changed.** An update takes 10 to 20 minutes, mostly waiting for the sites, and the index 1 second when no code has changed.
- **Checks its own benchmark.** Each question stores a quote from the right article, so a changed law breaks the evaluation instead of silently spoiling it.

## Limits

- The questions were written by a model from the article text, each with one right article. Real questions are vaguer and often need several rules at once. Kazan and Tatarstan have only about 20 questions each.
- The assistant was measured on the smaller base, not on the whole folder.
- The speed and accuracy of vector search were measured on the codes only, not at the size of the whole folder.
- Orders of ministries and rulings in individual cases are left out on purpose: the state bank does not reliably mark repealed orders, and there are millions of rulings.
- One-off acts are filtered out by title, so a useful act can be missed.

## Run it

The texts need nothing: clone the repository and point an assistant at `laws/`. Expect about 110 MB to download and 800 MB on disk.

The programs need a Mac with Apple Silicon, Go 1.27 and Xcode Command Line Tools:

```sh
go build -o bin/ ./cmd/...
./bin/rulaw-build index --no-vectors
./bin/rulaw search --mode words "задержка заработной платы приостановить работу"
./bin/rulaw get "ТК 142"
```

Search by meaning also needs a 3.4 GB model and about 2 h 20 min to embed the codes, see [the manual](README.ru.md#установка).

```sh
go test ./...
go run ./eval/corpus
```

## Update the laws

```sh
caffeinate -i ./bin/rulaw-build fetch       # texts from the official sites, 10 to 20 minutes
./bin/rulaw-build index                     # search base, only the articles that changed
git add laws && git commit -m "Update laws" # git is the only place that keeps the old texts
```

Add `--no-vectors` to `index` if you have not downloaded the model. `caffeinate` keeps the Mac awake, because sleep cuts the network. An interrupted run continues when you start it again.

**When to run it**

- Once a month.
- Right after 1 January, 1 March and 1 September, when the largest batches of changes take effect. On 28 December 2026 the sources already listed new versions of 148 texts for 1 January 2027 and of 117 for 1 March.
- Before you rely on a text for something important.

**What `fetch` prints**

| Field | Meaning | What to do |
|---|---|---|
| `updated`, `added`, `removed` | texts that changed, appeared or are no longer in force | nothing, `git diff` shows the changes |
| `failed` | the source did not answer or sent a broken text, the old text stays | run `fetch` again |
| `outdated` | the source has not applied a published amendment yet | nothing, the file carries a warning and names the amendment |
| `new` | published laws that [SOURCES.md](SOURCES.md) lacks | add a line for those you need |
| `repealed` | acts with their own line in SOURCES.md that are no longer in force | move the line to the section «Не скачивается» |

If a site does not deliver its official list within 5 minutes, its documents stay as they are, `failed` says so, and the rest is updated. The [manual](README.ru.md#как-обновлять) has the details.

## License

The code is [MIT](LICENSE). `llama.cpp` and `libomp` ship with their own licenses in `internal/embed/llama/lib`, and `vec1.c` is in the public domain. The texts in `laws/` are official documents, which Russian copyright does not cover (Civil Code, article 1259, paragraph 6).

This is not legal advice. Every file links to its official source: check it before relying on the text.
