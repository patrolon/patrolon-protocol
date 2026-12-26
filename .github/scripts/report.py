"""Short job reports for the run page and for the summary job.

Usage: python3 -I report.py <kind>. Each report appends a block to
GITHUB_STEP_SUMMARY and sets the step output "detail". It reports "no result"
rather than "clean" when a tool left nothing to read, and it never decides
whether a job passes: the check itself does that.
"""

import json
import os
import re
import sys
from pathlib import Path

TMP = Path(os.environ.get("RUNNER_TEMP", "."))
ANSI = re.compile(r"\x1b\[[0-9;]*m")
SEVERITIES = ("CRITICAL", "HIGH", "MEDIUM", "LOW", "UNKNOWN")


def clean(text, limit=200):
    """Keep only characters that cannot turn into markup."""
    return re.sub(r"[^A-Za-z0-9 ._,:;/%()+=@-]", "_", str(text))[:limit]


def read(path):
    try:
        return ANSI.sub("", Path(path).read_text(errors="replace"))
    except OSError:
        return ""


def read_json(path):
    try:
        return json.loads(read(path))
    except ValueError:
        return None


def table(head, rows):
    lines = ["| " + " | ".join(head) + " |", "|" + "---|" * len(head)]
    lines += ["| " + " | ".join(str(cell) for cell in row) + " |" for row in rows]
    return "\n".join(lines)


def emit(title, detail, body=""):
    detail = clean(detail)
    with open(os.environ.get("GITHUB_STEP_SUMMARY", os.devnull), "a") as out:
        out.write(f"### {title}\n\n{detail}\n\n")
        if body:
            out.write(body + "\n\n")
    with open(os.environ.get("GITHUB_OUTPUT", os.devnull), "a") as out:
        out.write(f"detail={detail}\n")


def go_test_stream():
    """Turn `go test -json` back into its usual log and keep the counts."""
    counts = {"pass": 0, "fail": 0, "skip": 0}
    packages = {}
    for line in sys.stdin:
        try:
            event = json.loads(line)
        except ValueError:
            event = None
        if not isinstance(event, dict):
            sys.stdout.write(line)
            continue
        action, output = event.get("Action"), event.get("Output", "")
        # Without -v go test stays quiet about passing tests; so does this.
        if output and not re.match(r"\s*(=== (RUN|PAUSE|CONT|NAME)|--- PASS)", output):
            sys.stdout.write(output)
        if event.get("Test") and action in counts:
            counts[action] += 1
        covered = re.search(r"coverage: ([0-9.]+)% of statements", output)
        if covered and event.get("Package"):
            packages[event["Package"]] = covered.group(1)
    (TMP / "go-tests.json").write_text(json.dumps({"counts": counts, "packages": packages}))


def go_test():
    data = read_json(TMP / "go-tests.json")
    if not data:
        return emit("Tests", "no result")
    counts = data["counts"]
    total = ""
    profile = read(TMP / "go-cover.txt")
    found = re.search(r"total:.*?([0-9.]+)%", profile)
    if found:
        total = f", coverage {found.group(1)}%"
    detail = f"{counts['pass']} passed, {counts['fail']} failed, {counts['skip']} skipped{total}"
    rows = [(clean(name.split("github.com/patrolon/")[-1]), value + "%") for name, value in sorted(data["packages"].items())]
    body = ""
    if rows:
        body = "<details><summary>Coverage by package</summary>\n\n" + table(("Package", "Coverage"), rows) + "\n\n</details>"
    emit("Tests (race detector)", detail, body)


def js_test():
    results = read_json(TMP / "test-results.json")
    if not results:
        return emit("Tests", "no result")
    detail = f"{results.get('numPassedTests', 0)} passed, {results.get('numFailedTests', 0)} failed, {results.get('numPendingTests', 0)} skipped"
    body = ""
    total = (read_json("coverage/coverage-summary.json") or {}).get("total")
    if total:
        detail += f", coverage {total['lines']['pct']}% of lines"
        body = table(("Lines", "Statements", "Branches", "Functions"),
                     [[f"{total[key]['pct']}%" for key in ("lines", "statements", "branches", "functions")]])
    emit("Tests", detail, body)


def govulncheck():
    log = read(TMP / "govulncheck.log")
    found = len(set(re.findall(r"^Vulnerability #\d+: (\S+)", log, re.M)))
    if "No vulnerabilities found" in log:
        detail = "0 vulnerabilities reachable from the code"
    elif found:
        detail = f"{found} vulnerabilities reachable from the code"
    else:
        detail = "no result"
    emit("govulncheck", detail)


def bun_audit():
    log = read(TMP / "audit.log")
    clean_run = re.search(r"No vulnerabilities found \(checked (\d+) packages\)", log)
    found = re.search(r"^(\d+) vulnerabilit(?:y|ies) \(([^)]*)\)", log, re.M)
    if clean_run:
        detail = f"0 high or critical, {clean_run.group(1)} packages checked"
    elif found:
        detail = f"{found.group(1)} vulnerabilities ({found.group(2)})"
    else:
        detail = "no result"
    emit("bun audit", detail)


def gitleaks():
    log = read(TMP / "gitleaks.log")
    commits = re.search(r"(\d+) commits scanned", log)
    leaks = re.search(r"leaks found: (\d+)", log)
    if leaks:
        detail = f"{leaks.group(1)} leaks"
    elif "no leaks found" in log:
        detail = "0 leaks"
    else:
        detail = "no result"
    if commits and detail != "no result":
        detail += f" in {commits.group(1)} commits (full history)"
    emit("gitleaks", detail)


def semgrep():
    found = re.search(r"Ran (\d+) rules? on (\d+) files?: (\d+) findings?", read(TMP / "semgrep.log"))
    detail = f"{found.group(3)} findings, {found.group(1)} rules on {found.group(2)} files" if found else "no result"
    emit("semgrep", detail)


def hadolint():
    path = TMP / "hadolint.log"
    if not path.exists():
        return emit("hadolint", "no result")
    codes = re.findall(r"\b(?:DL|SC)\d{4} (error|warning|info|style)", read(path))
    levels = ", ".join(f"{codes.count(level)} {level}" for level in ("error", "warning", "info", "style") if level in codes)
    emit("hadolint", levels or "0 findings")


def fuzz():
    log = read(TMP / "fuzz.log")
    execs = re.findall(r"execs: (\d+)", log)
    if not execs:
        return emit("Fuzzing", "no result")
    verdict = "no failing input" if re.search(r"^ok\s", log, re.M) else "failed"
    emit("Fuzzing", f"{execs[-1]} executions, {verdict}")


def links():
    found = re.search(r"(\d+) pages, (\d+) local links and assets, (\d+) README links, none broken", read(TMP / "links.log"))
    if not found:
        return emit("Links", "broken links or no result")
    emit("Links", f"{found.group(1)} pages, {found.group(2)} local links and {found.group(3)} README links, none broken")


def image():
    rows, parts = [], []
    for arch in ("amd64", "arm64"):
        report = read_json(TMP / f"trivy-{arch}.json")
        size = read(TMP / f"size-{arch}").strip()
        megabytes = f"{int(size) / 1e6:.1f} MB" if size.isdigit() else "not built"
        if report is None:
            rows.append((arch, megabytes, *["?"] * (len(SEVERITIES) + 1)))
            parts.append(f"{arch}: {megabytes}, not scanned")
            continue
        results = report.get("Results") or []
        vulns = [v.get("Severity") for r in results for v in r.get("Vulnerabilities") or []]
        secrets = sum(len(r.get("Secrets") or []) for r in results)
        rows.append((arch, megabytes, *[vulns.count(level) for level in SEVERITIES], secrets))
        parts.append(f"{arch}: {megabytes}, {vulns.count('CRITICAL')} critical, {vulns.count('HIGH')} high")
    head = ("Platform", "Size", *[level.title() for level in SEVERITIES], "Secrets")
    emit("Image and Trivy scan", "; ".join(parts), table(head, rows))


def publish():
    name = os.environ["IMAGE"]
    digest = os.environ.get("DIGEST", "")
    if not re.fullmatch(r"sha256:[0-9a-f]{64}", digest):
        return emit("Release", "the image was not pushed")
    tags = [clean(tag.rsplit(":", 1)[-1]) for tag in os.environ.get("TAGS", "").split()]
    signed = os.environ.get("SIGNED") == "success"
    identity = clean(f"https://github.com/{os.environ['GITHUB_REPOSITORY']}/.github/workflows/ci.yml@{os.environ['GITHUB_REF']}", 300)
    attested = {"success": "yes", "skipped": "no (private repository)"}.get(os.environ.get("ATTESTED", ""), "failed")
    body = table(("Item", "Value"), [
        ("Image", f"`{name}`"),
        ("Tags", ", ".join(f"`{tag}`" for tag in tags)),
        ("Digest", f"`{digest}`"),
        ("Platforms", "linux/amd64, linux/arm64"),
        ("SBOM and BuildKit provenance", "yes"),
        ("Signed with cosign", "yes" if signed else "**no**"),
        ("GitHub attestation", attested),
    ])
    if signed:
        body += ("\n\nVerify the signature:\n\n```sh\n"
                 f"cosign verify {name}@{digest} \\\n"
                 f"  --certificate-identity {identity} \\\n"
                 "  --certificate-oidc-issuer https://token.actions.githubusercontent.com\n```")
    emit("Release", f"{', '.join(tags)} pushed, {'signed' if signed else 'NOT signed'}", body)


def deploy():
    url = os.environ.get("DEPLOY_URL", "")
    if not re.fullmatch(r"https://[A-Za-z0-9.-]+(/[A-Za-z0-9._/-]*)?", url):
        return emit("Deployment", "no deployment URL")
    emit("Deployment", url)


KINDS = {
    "go-test-stream": go_test_stream, "go-test": go_test, "js-test": js_test,
    "govulncheck": govulncheck, "bun-audit": bun_audit, "gitleaks": gitleaks,
    "semgrep": semgrep, "hadolint": hadolint, "fuzz": fuzz, "links": links,
    "image": image, "publish": publish, "deploy": deploy,
}

if __name__ == "__main__":
    KINDS[sys.argv[1]]()
