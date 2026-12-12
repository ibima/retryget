# retryget

Reads a list of URLs, issues HTTP GETs, and retries failures with capped
exponential backoff. Results land on stdout as JSON so a run can be diffed or
piped into another tool.
