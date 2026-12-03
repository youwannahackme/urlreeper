# URLReeper

```text
██╗   ██╗██████╗ ██╗     ██████╗ ███████╗███████╗██████╗ ███████╗██████╗ 
██║   ██║██╔══██╗██║     ██╔══██╗██╔════╝██╔════╝██╔══██╗██╔════╝██╔══██╗
██║   ██║██████╔╝██║     ██████╔╝█████╗  █████╗  ██████╔╝█████╗  ██████╔╝
██║   ██║██╔══██╗██║     ██╔══██╗██╔══╝  ██╔══╝  ██╔═══╝ ██╔══╝  ██╔══██╗
╚██████╔╝██║  ██║███████╗██║  ██║███████╗███████╗██║     ███████╗██║  ██║
 ╚═════╝ ╚═╝  ╚═╝╚══════╝╚═╝  ╚═╝╚══════╝╚══════╝╚═╝     ╚══════╝╚═╝  ╚═╝
```

**URLReeper** is a next-generation hybrid active and passive web crawling and spidering framework designed for security reconnaissance, asset discovery, and automation pipelines. It combines passive web archive extraction with high-throughput HTTP crawling and full Chromium-based headless browser automation.

* **Author:** whoami_404
* **GitHub:** [github.com/youwannahackme/urlreeper](https://github.com/youwannahackme/urlreeper)
* **License:** [MIT](LICENSE.md)

---

## 🚀 Engine Architecture

URLReeper features a modular pipeline that coordinates active HTTP fetchers, passive web archives, and headless browser sessions into a deduplicated, strictly scoped crawl queue.

```mermaid
graph TD
    Input["Target Input / List / Stdin"] --> Orchestrator{"URLReeper Orchestrator"}

    Orchestrator -->|"Option: -ps / -passive"| Passive["Passive Gathering Engine"]
    Orchestrator -->|"Option: Default"| Standard["Standard Active Engine"]
    Orchestrator -->|"Option: -hl / -hh"| Headless["Headless / Hybrid Browser Engine"]

    Passive -->|"Wayback CDX & OTX APIs"| PassiveResults["Historical URL Seeds"]
    Standard -->|"Fast Go HTTP Client"| StandardResults["Discovered Static Links"]
    Headless -->|"Chromium CDP / Rod"| HeadlessResults["Dynamic DOM, Forms & XHR Endpoints"]

    PassiveResults --> DeDup{"Deduplicator & Scope Validator"}
    StandardResults --> DeDup
    HeadlessResults --> DeDup

    DeDup -->|"Validated Scope"| CrawlQueue["Crawl Queue & Recursion"]

    CrawlQueue --> OutputWriter{"Output Pipeline"}
    OutputWriter -->|"Format: Plain / JSONL / Template"| Output["Stdout / File / Field Directory"]
```

### 1. Passive Discovery Engine
Discovers historical endpoints without directly connecting to target hosts:
* **Wayback Machine:** Queries Wayback CDX Server APIs to harvest cached and historical paths.
* **AlienVault OTX:** Fetches indexed URL databases for target domains.
* **Pipeline Seeding:** Discovered URLs are validated against scope, deduplicated, and enqueued for recursive crawling.

### 2. Standard Active Engine
Optimized for high-concurrency, low-latency crawling:
* Uses a sized wait group, connection pooling, cookie jar, and adaptive per-host throttle backoff.
* Parses links, forms, scripts, anchors, headers, and meta tags via GoQuery.
* Built-in path-similarity deduplication (Path Trie) prevents endless crawling of repetitive dynamic paths (e.g., `/user/1`, `/user/2`).
* Strict scope boundary validation guarantees out-of-scope domains are never leaked unless explicitly requested (`-do`).
* Instant idle-completion detection exits cleanly as soon as all workers and queued requests finish.

### 3. Headless & Hybrid Browser Engine
Uses [go-rod](https://github.com/go-rod/rod) to automate Chromium:
* **Dynamic SPAs:** Fully renders Single Page Applications (React, Angular, Vue, Next.js) to capture client-side routes and elements.
* **XHR/Fetch Interception:** Intercepts browser network requests to capture dynamic REST and GraphQL endpoints (`-xhr`).
* **DOM Interaction:** Supports automatic form detection and filling (`-aff`), event clicking, auto-login (`-al`), and CAPTCHA solving hooks.
* **Configurable Load Strategies:** `heuristic`, `domcontentloaded`, `load`, `networkidle`, or `none`.

---

## ✨ Features

* **Purple CLI Aesthetics:** Signature purple banner in execution and help menus (respects `-nc` / `--no-color` and `NO_COLOR`).
* **Pipeline-First Unix Design:** Reads targets from `-u`, `-l <file>`, `-l -`, or piped `stdin`, and outputs clean URLs/JSONL to `stdout` when `-silent` is enabled.
* **Zero Out-of-Scope Leaks:** Strict scope enforcement across standard, hybrid, and headless engines.
* **Kali Linux & Root Optimized:** Auto-detects root execution (`EUID == 0`) and activates `--no-sandbox` automatically; auto-resolves `chromium`, `chromium-browser`, and `google-chrome`.
* **Deep JavaScript Analysis:** Extracts endpoints from `.js` files using regex (`-jc`) and AST-based parsing (`-jsl` / `jsluice`).
* **Knowledge Base & Secret Extraction:** Classifies endpoints (`-kb-endpoints`) and extracts/validates leaked keys, tokens, and credentials (`-kb-secrets`, `-kb-validate-secrets`).
* **Smart URL Deduplication:** Fingerprints parameterized URLs (`-fsu`) and ignores redundant query arguments (`-iqp`).
* **Zero-Telemetry Fast Startup:** No background phone-home checks on startup; use `-up` explicitly to check GitHub releases.

---

## 🛠️ Installation

URLReeper requires **Go 1.26+**.

### Quick Install (`go install`)

```bash
go install -v github.com/youwannahackme/urlreeper/cmd/urlreeper@latest
```

To bypass Go's module proxy cache and pull the very latest commit directly from GitHub:

```bash
GOPROXY=direct go install -v github.com/youwannahackme/urlreeper/cmd/urlreeper@latest
```

### Build From Source

```bash
git clone https://github.com/youwannahackme/urlreeper.git
cd urlreeper
go build -o urlreeper ./cmd/urlreeper
```

### Linux / Kali Linux Setup

Install Chromium for headless (`-hl`) and hybrid (`-hh`) crawling:

```bash
sudo apt update && sudo apt install -y chromium
```

Ensure Go's `bin` directory is in your `$PATH`:

```bash
export PATH=$PATH:$(go env GOPATH)/bin
echo 'export PATH=$PATH:$(go env GOPATH)/bin' >> ~/.zshrc
```

Cross-compile for Linux from another OS:

```bash
GOOS=linux GOARCH=amd64 go build -o urlreeper ./cmd/urlreeper
chmod +x urlreeper
```

> [!NOTE]
> When running as `root` on Kali Linux, URLReeper automatically applies `--no-sandbox` and resolves `/usr/bin/chromium` so headless crawling works out of the box.

### Docker

```bash
docker build -t urlreeper .
docker run --rm urlreeper -u https://example.com -d 2 -silent
```

---

## 📖 CLI Usage

```text
Usage:
  urlreeper [flags]

Flags:
INPUT:
   -u, -url string[]      target url / list to crawl
   -l, -list string[]     target list to crawl (file or '-' for stdin)
   -ps, -passive          enable passive URL discovery from web archives (Wayback Machine, AlienVault OTX)
   -resume string         resume scan using resume.cfg
   -e, -exclude string[]  exclude host matching specified filter ('cdn', 'private-ips', cidr, ip, regex)

CONFIGURATION:
   -r, -resolvers string[]              list of custom resolver (file or comma separated)
   -d, -depth int                       maximum depth to crawl (default 3)
   -jc, -js-crawl                       enable endpoint parsing / crawling in javascript file
   -jsl, -jsluice                       enable jsluice parsing in javascript file (memory intensive)
   -ct, -crawl-duration value           maximum duration to crawl the target for (s, m, h, d) (default s)
   -kf, -known-files value              enable crawling of known files (all,robotstxt,sitemapxml), a minimum depth of 3 is required to ensure all known files are properly crawled.
   -mrs, -max-response-size int         maximum response size to read (default 4194304)
   -timeout int                         time to wait for request in seconds (default 10)
   -time-stable int                     time to wait until the page is stable in seconds (default 1)
   -aff, -automatic-form-fill           enable automatic form filling (experimental)
   -fx, -form-extraction                extract form, input, textarea & select elements in jsonl output
   -retry int                           number of times to retry the request (default 1)
   -x, -proxy string                    http/socks5 proxy to use
   -td, -tech-detect                    enable technology detection
   -H, -headers string[]                custom header/cookie to include in all http request in header:value format (file)
   -config string                       path to the urlreeper configuration file
   -fc, -form-config string             path to custom form configuration file
   -flc, -field-config string           path to custom field configuration file
   -s, -strategy string                 Visit strategy (depth-first, breadth-first) (default "depth-first")
   -iqp, -ignore-query-params           Ignore crawling same path with different query-param values
   -fsu, -filter-similar                filter crawling of similar looking URLs (e.g., /users/123 and /users/456)
   -fst, -filter-similar-threshold int  number of distinct values before a path position is treated as parameter (default 10)
   -tlsi, -tls-impersonate              enable experimental client hello (ja3) tls randomization
   -dr, -disable-redirects              disable following redirects
   -pc, -path-climb                     enable path climb (auto crawl parent paths)
   -kb, -knowledge-base                 enable knowledge base classification
   -kb-secrets                          enable secrets extractor in the knowledge base
   -kb-validate-secrets                 validate detected secrets against their provider (sends live API calls)
   -kb-endpoints                        enable endpoints extractor (classifies REST/GraphQL/SOAP/XHR requests)
   -mdp, -max-domain-pages int          maximum number of pages to crawl per domain (default unlimited)

DEBUG:
   -hc, -health-check        run diagnostic check up
   -elog, -error-log string  file to write sent requests error log
   -pprof-server             enable pprof server

HEADLESS:
   -hl, -headless                         enable headless crawling (experimental)
   -hh, -hybrid                           enable headless hybrid crawling (experimental)
   -sc, -system-chrome                    use local installed chrome browser instead of urlreeper installed
   -sb, -show-browser                     display browser window on screen during crawl
   -ho, -headless-options string[]        start headless chrome with additional options
   -nos, -no-sandbox                      start headless chrome in --no-sandbox mode
   -cdd, -chrome-data-dir string          path to store chrome browser data
   -scp, -system-chrome-path string       use specified chrome browser for headless crawling
   -noi, -no-incognito                    start headless chrome without incognito mode
   -cwu, -chrome-ws-url string            use chrome browser instance launched elsewhere with the debugger listening at this URL
   -xhr, -xhr-extraction                  extract xhr request url,method in jsonl output
   -mfc, -max-failure-count int           maximum number of consecutive action failures before stopping (default 10)
   -ed, -enable-diagnostics               enable diagnostics
   -pls, -page-load-strategy string       page load strategy (heuristic, load, domcontentloaded, networkidle, none) (default "heuristic")
   -dwt, -dom-wait-time int               time in seconds to wait after page load when using domcontentloaded strategy (default 5)
   -csp, -captcha-solver-provider string  captcha solver provider (e.g. capsolver)
   -csk, -captcha-solver-key string       captcha solver provider api key
   -al, -auto-login string                automatic login with username:password (headless only)

SCOPE:
   -cs, -crawl-scope string[]       in scope url regex to be followed by crawler
   -cos, -crawl-out-scope string[]  out of scope url regex to be excluded by crawler
   -fs, -field-scope string         pre-defined scope field (dn,rdn,fqdn) or custom regex (e.g., '(company-staging.io|company.com)') (default "rdn")
   -ns, -no-scope                   disables host based default scope
   -do, -display-out-scope          display external endpoint from scoped crawling

FILTER:
   -mr, -match-regex string[]        regex or list of regex to match on output url (cli, file)
   -fr, -filter-regex string[]       regex or list of regex to filter on output url (cli, file)
   -f, -field string                 field to display in output (url,path,fqdn,rdn,rurl,qurl,qpath,file,ufile,key,value,kv,dir,udir) (Deprecated: use -output-template instead)
   -sf, -store-field string          field to store in per-host output (url,path,fqdn,rdn,rurl,qurl,qpath,file,ufile,key,value,kv,dir,udir)
   -em, -extension-match string[]    match output for given extension (eg, -em php,html,js,none)
   -ef, -extension-filter string[]   filter output for given extension (eg, -ef png,css)
   -ndef, -no-default-ext-filter     remove default extensions from the filter list
   -mdc, -match-condition string     match response with dsl based condition
   -fdc, -filter-condition string    filter response with dsl based condition
   -duf, -disable-unique-filter      disable duplicate content filtering
   -fpt, -filter-page-type string[]  filter response with page type (e.g. error,captcha,parked)

RATE-LIMIT:
   -c, -concurrency int                number of concurrent fetchers to use (default 10)
   -p, -parallelism int                number of concurrent inputs to process (default 10)
   -rd, -delay int                     request delay between each request in seconds
   -rl, -rate-limit int                maximum requests to send per second (default 150)
   -rlm, -rate-limit-minute int        maximum number of requests to send per minute
   -hrl, -host-rate-limit int          maximum requests to send per second per host
   -hrlm, -host-rate-limit-minute int  maximum number of requests to send per minute per host

UPDATE:
   -up, -update                 update urlreeper to latest version
   -duc, -disable-update-check  disable automatic urlreeper update check

OUTPUT:
   -o, -output string                     file to write output to
   -ot, -output-template string           custom output template
   -sr, -store-response                   store http requests/responses
   -srd, -store-response-dir string       store http requests/responses to custom directory
   -ncb, -no-clobber                      do not overwrite output file
   -sfd, -store-field-dir string          store per-host field to custom directory
   -or, -omit-raw                         omit raw requests/responses from jsonl output
   -ob, -omit-body                        omit response body from jsonl output
   -lof, -list-output-fields              list of fields to output in jsonl format
   -eof, -exclude-output-fields string[]  exclude fields from jsonl output
   -j, -json                              write output in jsonl format
   -jsonl                                 write output in jsonl format
   -nc, -no-color                         disable output content coloring (ANSI escape codes)
   -silent                                display output only
   -v, -verbose                           display verbose output
   -debug                                 display debug output
   -version                               display project version
```

---

## 💡 Quick Examples

### High-Speed Standard Crawl
```bash
urlreeper -u https://example.com -d 3 -jc
```

### Crawl a List of Targets Through a Proxy
```bash
urlreeper -l targets.txt -d 2 -x http://127.0.0.1:8080 -o urls.txt
```

### Fast Headless Crawl (SPAs & Modern Web Apps)
```bash
urlreeper -u https://example.com -d 3 -hl -pls domcontentloaded -dwt 1 -iqp -ct 3m
```

### Hybrid Crawl with XHR & Secret Extraction (JSONL)
```bash
urlreeper -u https://example.com -hh -xhr -kb-secrets -j -o results.jsonl
```

### Passive Archive Reconnaissance
```bash
urlreeper -u example.com -ps -d 1 -o passive_endpoints.txt
```

### Clean Pipeline Chaining (Stdin & Stdout)
```bash
# Pipe from a target list via stdin (-l - or implicit stdin)
cat targets.txt | urlreeper -silent | vulncat -l - --silent

# Feed discovered JS files straight into jshunter
urlreeper -u https://example.com -jc -em js -silent | jshunter -l - -s

# Verify live endpoints with httpx
cat targets.txt | urlreeper -l - -silent | httpx -silent
```

### Run Diagnostics / Health Check
```bash
urlreeper -hc
```

---

## 📄 License

This project is licensed under the MIT License. See [LICENSE.md](LICENSE.md) for details.
