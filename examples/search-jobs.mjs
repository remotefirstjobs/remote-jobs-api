// Prints title, company and job page of the newest remote Python jobs. Node 18 or later.
const url = new URL("https://remotefirstjobs.com/api/search-jobs");
url.searchParams.set("query", "python");
url.searchParams.set("page", "0");

const res = await fetch(url);
if (!res.ok) throw new Error(`HTTP ${res.status}: ${await res.text()}`);
const { jobs } = await res.json();
for (const job of jobs ?? []) {
  console.log(`${job.title} | ${job.company_name} | ${job.url}`);
}
