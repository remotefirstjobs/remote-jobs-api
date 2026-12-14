#!/bin/sh
# Prints one page of remote Python jobs as JSON.
curl -sS "https://remotefirstjobs.com/api/search-jobs?query=python&page=0"
