# Job drafting with AI

`POST /api/v1/companies/{companyID}/jobs/suggest` with `{"briefing": "..."}`
(20 to 4000 characters) drafts a job and its criteria from a recruiter's free
text. It saves nothing: the response uses the field names of the create job and
add criterion requests (`job`, `criteria`), plus `assumptions` (what the AI
deduced, never turned into requirements) and `warnings`. The recruiter reviews
the draft and saves it with `POST .../jobs` and `POST .../jobs/{jobID}/criteria`.

Good criteria are what make the resume evaluation good, so the drafter is asked
for criteria that can be checked in a resume, with a description of how to
recognize each one. It never creates criteria based on personal characteristics
(age, gender, appearance and the like) and warns when the briefing asks for
them. Warnings about too many mandatory criteria, too few criteria or criteria
that all weigh the same are added by the backend itself, in
`jobs/app/suggestion_validation.go`, so they do not depend on the AI.

It uses the same provider as the resume evaluation and fails with `429
AI_RATE_LIMITED` or `503 AI_UNAVAILABLE` when the provider is busy or down.

# Resume evaluation with AI

Recruiters evaluate the applications of a published job on demand; nothing is
evaluated automatically.

- `POST /api/v1/companies/{companyID}/jobs/{jobID}/applications/evaluate`
  evaluates every pending or failed application in background and answers `202`
  with `{"queued": n}`. The same endpoint with `/{applicationID}/evaluate`
  evaluates (or re-evaluates) one application.
- `GET .../applications` lists applications in ranking order. Poll it while any
  `evaluation.status` is `evaluating`. `GET .../applications/{applicationID}`
  adds, for every criterion, the rating, the evidence, the reasoning and the
  resume entries it cites, plus the `profile` (the resume as it was read).

## How an application is evaluated

Two AI steps, so the second one never reads the PDF:

1. **Extraction** splits the resume into entries with IDs (`E1`, `E2`, ...):
   jobs, education, projects, skills. It is done once per application and stored.
   It leaves out personal data (name, contact, address, photo, nationality, age),
   so the candidate is evaluated blind: the second step never sees who the person is.
2. **Evaluation** rates every criterion from those entries, with today's date.
   Each rating cites the entries it comes from, and the backend rejects an answer
   that cites an entry that does not exist.

Ratings have four levels, worth points that are weighted by each criterion's
importance (`jobs/domain/rating.go`, `jobs/domain/scoring.go`):

| Rating | Meaning | Points |
|---|---|---|
| `none` | nothing in the resume supports it | 0 |
| `weak` | an indirect mention, or little experience | 35 |
| `medium` | meets what the criterion asks, with clear evidence | 70 |
| `strong` | clearly exceeds it, with concrete results tied to the skill | 100 |

The numbers that depend on dates are calculated by the backend, not by the AI:
how long each job lasted and the months covered by the jobs a rating cites
(`evidence_months`, with overlapping jobs counted once). A rating that the AI
infers from a technology the resume names, such as NestJS implying TypeScript,
is marked `inferred` and limited to `medium`. In the criterion `score` field,
the rating is also given as a level from 0 (`none`) to 3 (`strong`).

The ranking puts applications that meet every mandatory criterion first (a
rating of at least `weak`), then orders them by the weighted score.
Re-evaluating one application reads its resume again; "evaluate pending" reuses
the profile that was already stored.

## Provider

The provider is chosen with `AI_PROVIDER` (see `.env.example`). Without a
`GEMINI_API_KEY` the fake providers are used: they consult no AI and only give
deterministic results so the flow can be tried for free. With Gemini, the resume
PDF is sent to Google, so tell candidates and check the provider's data terms.
When Gemini refuses a request, the status and message it sent are written to the
server log (never to the client), for example `503 high demand` when the model
is overloaded.

To judge the quality of the AI by hand with real resumes, see
`jobs/infra/ai/live_test.go`: it runs both steps on a PDF several times and shows
which ratings change between runs.

# Database migrations

Set `DATABASE_URL` in `.env`, then run migrations from the backend directory:

```sh
go run ./cmd/migrate up
```

Migrations live in `db/migrations` as numbered SQL files, for example
`00004_add_applications.sql`. Each file contains an `-- +goose Up` section and
can include a `-- +goose Down` section for rolling back that migration. Run
`go run ./cmd/migrate down` to roll back the latest migration.

The migration command uses Goose to apply pending files. `sqlc generate` reads
the same directory through `sqlc.yaml` when generating Go persistence code.

For a fresh local schema, run `make db-reset`. This drops every object in the
configured database's `public` schema, recreates the schema, and applies all
Goose migrations. It deletes data in that schema, so use it only for a database
you intend to reset.
