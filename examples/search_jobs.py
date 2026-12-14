"""Prints title, company and job page of the newest remote Python jobs."""

import json
import urllib.parse
import urllib.request

params = urllib.parse.urlencode({"query": "python", "page": 0})
url = f"https://remotefirstjobs.com/api/search-jobs?{params}"

with urllib.request.urlopen(url) as res:
    data = json.load(res)

for job in data["jobs"] or []:
    print(f"{job['title']} | {job['company_name']} | {job['url']}")
