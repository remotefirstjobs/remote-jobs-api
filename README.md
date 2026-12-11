<div align="center">

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/hero-dark.svg">
  <img alt="Remote Jobs API by Remote First Jobs. Free remote jobs as JSON. No key, no sign-up." src=".github/assets/hero-light.svg" width="100%">
</picture>

# Remote Jobs API

**Free, no key.** Remote jobs from company career pages, as JSON.

[![Remote First Jobs][badge-site]](https://remotefirstjobs.com)
[![API: free, no key][badge-free]](https://remotefirstjobs.com/jobs-api)
[![format: JSON][badge-json]](#response)
[![docs: /jobs-api][badge-docs]](https://remotefirstjobs.com/jobs-api)

[Remote First Jobs](https://remotefirstjobs.com) · [API docs](https://remotefirstjobs.com/jobs-api) · [OpenAPI spec](openapi.yaml) · [Examples](examples) · [RSS feeds](https://github.com/remotefirstjobs/remote-jobs-rss) · [MCP server](https://github.com/remotefirstjobs/remote-jobs-mcp)

</div>

## Quick start

```bash
curl "https://remotefirstjobs.com/api/search-jobs?query=python&category=software_development"
```

You get the newest matching jobs back as JSON, 100 a page.

## API, RSS or MCP

| | What you get | Use it for | Page |
|---|---|---|---|
| **API** (this repo) | JSON, search by text and category, up to 5 pages of 100 jobs | Your app, site or job board | [/jobs-api](https://remotefirstjobs.com/jobs-api) |
| [RSS](https://github.com/remotefirstjobs/remote-jobs-rss) | One feed per category and skill, the newest 100 jobs | An RSS reader, Slack, a webhook | [/rss](https://remotefirstjobs.com/rss) |
| [MCP](https://github.com/remotefirstjobs/remote-jobs-mcp) | Job search as tools for AI apps | AI assistants and code editors that support MCP | [/mcp](https://remotefirstjobs.com/mcp) |

## Request

`GET https://remotefirstjobs.com/api/search-jobs`

| Parameter | What it does |
|---|---|
| `query` | Full-text search, for example `python` or `react engineer`. |
| `category` | One job category, see the list below. `software-development` and `software_development` both work. |
| `page` | Page number from 0 to 4, default 0. Each page holds up to 100 jobs. |

Categories: `software_development`, `cybersecurity`, `customer_service`, `design`, `marketing`, `sales`,
`product`, `business`, `data`, `devops`, `finance_legal`, `human_resources`, `qa`, `writing`,
`project_management`, `all_others`.

- Jobs are sorted newest first and reach the free API 24 hours after they go live on the site.
- Responses are cached for 10 minutes, so there is no need to call more often.
- CORS is open (`Access-Control-Allow-Origin: *`), so a browser page can call the API directly.
- A bad parameter returns HTTP 400 with `{"kind": "invalid_argument", "message": "..."}`.

The full contract is in [openapi.yaml](openapi.yaml) (OpenAPI 3.1).

## Response

One real job, trimmed:

```json
{
  "_README_": "Hello! Thank you for using the Remote First Jobs API! …",
  "page": 0,
  "jobs_count": 100,
  "jobs": [
    {
      "id": "senior-software-engineer-backend-trust-infra-890277",
      "url": "https://remotefirstjobs.com/companies/affirm/jobs/senior-software-engineer-backend-trust-infra-890277",
      "company_name": "Affirm",
      "company_logo": "https://cdn.remotefirstjobs.com/logo/affirm.com-aa24b6d186-2.webp",
      "title": "Senior Software Engineer, Backend (Trust Infra)",
      "category": "software_development",
      "seniority": "senior",
      "description": "<p>At Affirm, we exist for the moments that matter …",
      "salary_min": 195000,
      "salary_max": 255000,
      "locations": ["United States"],
      "published_at": "2026-11-27T22:30:10"
    }
  ]
}
```

| Field | Meaning |
|---|---|
| `_README_` | The usage rules, as plain text. |
| `page` | The page you asked for. |
| `jobs_count` | Number of jobs on this page. |
| `jobs` | The jobs, newest first; `null` when nothing matches. |
| `id` | Job ID. |
| `url` | The job page on Remote First Jobs. Link each job here. |
| `company_name`, `company_logo` | Company name and logo URL; the logo may be `null`. |
| `title` | Job title. |
| `category`, `seniority` | Category and seniority values; empty when unknown. |
| `description` | The full job description as HTML. |
| `salary_min`, `salary_max` | Yearly pay in US dollars; `0` or `null` when the job lists none. |
| `locations` | Up to 3 countries. |
| `published_at` | When the job went live, as `YYYY-MM-DDTHH:MM:SS` with no time zone. |

## Examples

Each example fetches one page of Python jobs. The curl one prints the JSON; the others print title, company and
job page, with the standard library only.

| Language | File | Run |
|---|---|---|
| curl | [examples/curl.sh](examples/curl.sh) | `sh examples/curl.sh` |
| JavaScript | [examples/search-jobs.mjs](examples/search-jobs.mjs) | `node examples/search-jobs.mjs` |
| Python | [examples/search_jobs.py](examples/search_jobs.py) | `python3 examples/search_jobs.py` |
| Go | [examples/search_jobs.go](examples/search_jobs.go) | `go run examples/search_jobs.go` |

## How it works

<picture>
  <source media="(prefers-color-scheme: dark)" srcset=".github/assets/how-it-works-dark.svg">
  <img alt="Company career pages, then Remote First Jobs, then GET /api/search-jobs, then your app or site" src=".github/assets/how-it-works-light.svg" width="100%">
</picture>

## Data terms and credit

The API is free under the rules of the API page:

- Credit Remote First Jobs as the source and link each job to its `url` on Remote First Jobs.
- Do not submit these jobs to third-party websites such as LinkedIn Jobs or Google Jobs, do not pass them on
  to other services as a feed or dataset, and do not resell them.
- Access can be denied when the rules are broken.

The [API page](https://remotefirstjobs.com/jobs-api) holds the full rules and the paid plans, which add jobs
as soon as they go live. The job data stays under the [Remote First Jobs terms](https://remotefirstjobs.com/terms).

## Support

Questions and reports go through the [contact page](https://remotefirstjobs.com/contact-us).

Remote First Jobs was previously called JobsCollider. Links to the old repo redirect here, and jobscollider.com
links redirect to remotefirstjobs.com.

## License

The docs, spec and examples in this repo are under the [MIT License](LICENSE). The job data the API serves
stays under the [Remote First Jobs terms](https://remotefirstjobs.com/terms).

---

<div align="center">

[remotefirstjobs.com](https://remotefirstjobs.com) · [Remote Jobs API](https://remotefirstjobs.com/jobs-api) · [Remote Jobs RSS](https://remotefirstjobs.com/rss)

</div>

[badge-site]: https://img.shields.io/badge/remotefirstjobs.com-E9003E?style=flat-square&labelColor=0F1215&logo=data%3Aimage%2Fsvg%2Bxml%3Bbase64%2CPHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAzMDAgMzAwIj48cmVjdCB3aWR0aD0iMzAwIiBoZWlnaHQ9IjMwMCIgcng9IjQ4IiBmaWxsPSIjRTkwMDNFIi8%2BPHBhdGggZD0iTTEwMy4yMTEgMjEyLjIxOEwxMDIuODk0IDE3OS4xNTNDMTAyLjg5NCAxNTYuMDYgMTAzLjUyOSAxMzguNjUzIDEwNC44MDEgMTI2LjkzMkMxMDYuMDcyIDExNS4yMTEgMTA2LjcwOCAxMDkgMTA2LjcwOCAxMDguM0MxMDkuMDM4IDEwMi4xNzcgMTEzLjQ4OCA5OS4xMTU2IDEyMC4wNTcgOTkuMTE1NkMxMjEuNTQgOTkuMTE1NiAxMjIuMjgyIDk5LjgxNTMgMTIyLjI4MiAxMDEuMjE1QzEyMi4yODIgMTAxLjM5IDEyMi4wNyAxMDIuNzg5IDEyMS42NDYgMTA1LjQxNEMxMTcuODMyIDEyOS45MDYgMTE1LjkyNSAxNjIuMjcxIDExNS45MjUgMjAyLjUwOUMxMTUuOTI1IDIwNy40MDcgMTE2Ljc3MyAyMTguNjA0IDExOC40NjggMjM2LjA5OEMxMjAuMTYzIDI1My41OTMgMTIwLjkwNCAyNjMuNzQgMTIwLjY5MyAyNjYuNTM5QzEyMC40ODEgMjY5LjUxMyAxMTguNzg2IDI3MSAxMTUuNjA3IDI3MUMxMDguODI3IDI3MC40NzUgMTAxLjMwNCAyNjYuMTAyIDkzLjA0MDQgMjU3Ljg3OUM4NC45ODg1IDI0OS42NTYgNzcuNDY2MiAyMzkuMjQ3IDcwLjQ3MzggMjI2LjY1MUM2My40ODEzIDIxNC4wNTUgNTcuNjU0MSAxOTkuMzYgNTIuOTkyNSAxODIuNTY1QzQ4LjMzMDggMTY1Ljc3IDQ2IDE0OS4zMjUgNDYgMTMzLjIzQzQ2IDExNy4xMzUgNTAuMDI2IDEwMC4zNCA1OC4wNzggODIuODQ1NkM2Mi43Mzk2IDczLjA0ODYgNjguMjQ4OSA2NC4xMjYzIDc0LjYwNTcgNTYuMDc4OEM4MS4xNzQ0IDQ4LjAzMTQgODkuNzU2MSA0MS4zODM0IDEwMC4zNTEgMzYuMTM1QzExMC45NDYgMzAuNzExNyAxMjIuNiAyOCAxMzUuMzEzIDI4QzE1OC44MzQgMjggMTc3LjkwNCAzNi40ODQ4IDE5Mi41MjUgNTMuNDU0N0MyMDcuMzU3IDcwLjI0OTUgMjE0Ljc3NCA4OS40MDYxIDIxNC43NzQgMTEwLjkyNEMyMTQuNzc0IDEzNi4xMTcgMjA0LjkyMSAxNTUuMDk5IDE4NS4yMTQgMTY3Ljg2OUMxNzQuNjE5IDE3NC44NjcgMTYxLjggMTc5LjA2NiAxNDYuNzU2IDE4MC40NjVDMTQ1LjI3MiAxODAuODE2IDE0NC41MzEgMTgxLjUxNSAxNDQuNTMxIDE4Mi41NjVDMTQ0LjUzMSAxODYuMDY0IDE0OC40NSAxOTIuNDQ5IDE1Ni4yOTEgMjAxLjcyMUMxNjQuMzQyIDIxMC44MTggMTc1LjA0NCAyMTkuOTE2IDE4OC4zOTMgMjI5LjAxM0MyMDEuOTU0IDIzNy45MzUgMjE0Ljc3NCAyNDIuODMzIDIyNi44NTIgMjQzLjcwOEMyMzQuNjkxIDI0My43MDggMjM4LjgwNyAyNDIuOTAyIDI0NC41IDIzOEMyNDYuNjE5IDIzNS45MDEgMjQ5LjQ1IDIzNS43MjUgMjUwIDIzNkMyNTIgMjM3IDI1NC41IDIzOS44NDMgMjU0LjUgMjQyQzI1NC41IDI0MyAyNTUuMzUxIDI0NC43NTggMjUwLjA1NCAyNDkuNDgyQzI0NC43NTYgMjU0LjAzIDIzOS42NzEgMjU3Ljc5MSAyMzQuNzk4IDI2MC43NjZDMjIzLjU2NyAyNjcuNTg5IDIxMC44NTMgMjcxIDE5Ni42NTcgMjcxQzE4Mi42NzIgMjcxIDE3MC41OTQgMjY3LjUwMSAxNjAuNDIzIDI2MC41MDNDMTUwLjQ2NCAyNTMuNTA2IDE0Mi44MzUgMjQ0LjMyMSAxMzcuNTM4IDIzMi45NDlDMTI3LjE1NSAyMTAuNzMxIDEyMS45NjQgMTg3LjI4OCAxMjEuOTY0IDE2Mi42MjFDMTIxLjk2NCAxNTkuOTk3IDEyMy4xMjkgMTU4LjY4NSAxMjUuNDYgMTU4LjY4NUMxMjYuMzA4IDE1OC44NTkgMTI3Ljc5MSAxNTkuNjQ3IDEyOS45MSAxNjEuMDQ2QzEzNi4wNTQgMTY1LjA3IDE0My4yNTkgMTY3LjQzMiAxNTEuNTIzIDE2OC4xMzJDMTYxLjA1OSAxNjguMTMyIDE2OC4yNjMgMTY0LjgwOCAxNzMuMTM2IDE1OC4xNkMxNzguMjIyIDE1MS4zMzcgMTgwLjc2NSAxNDIuNDE1IDE4MC43NjUgMTMxLjM5M0MxODAuNzY1IDEyMC4xOTcgMTc4LjMyNyAxMDguODI1IDE3My40NTQgOTcuMjc4NkMxNjguNTggODUuNTU3MyAxNjAuNjM0IDc1LjMyMjkgMTQ5LjYxNiA2Ni41NzU2QzEzOC41OTcgNTcuODI4MyAxMjUuODg0IDUzLjQ1NDcgMTExLjQ3NSA1My40NTQ3QzEwMC4yNDUgNTMuNDU0NyA4OC45MDg1IDYwLjM2NSA3Ny40NjYzIDc0LjE4NThDNjYuMjM1OCA4OC4wMDY1IDYwLjYyMDcgMTA0LjUzOSA2MC42MjA3IDEyMy43ODNDNjAuNjIwNyAxMzguNDc4IDY0LjExNjkgMTU0LjgzNiA3MS4xMDk0IDE3Mi44NTVDNzguMTAxOSAxOTAuNyA4OC4yNzI4IDIwNi43MDcgMTAxLjYyMiAyMjAuODc4SDEwMS45NEMxMDIuNTc2IDIyMC44NzggMTAyLjg5NCAyMjAuMTc4IDEwMi44OTQgMjE4Ljc3OUwxMDMuMjExIDIxMi4yMThaIiBmaWxsPSIjZmZmIi8%2BPC9zdmc%2B
[badge-free]: https://img.shields.io/badge/API-free%2C%20no%20key-135BF9?style=flat-square&labelColor=0F1215
[badge-json]: https://img.shields.io/badge/format-JSON-135BF9?style=flat-square&labelColor=0F1215
[badge-docs]: https://img.shields.io/badge/docs-%2Fjobs--api-135BF9?style=flat-square&labelColor=0F1215
