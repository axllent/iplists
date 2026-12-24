# IP Lists

This repository contains a curated collection of IP and CIDR addresses associated with various networks (both beneficial and malicious) for use in WAFs and/or firewalls.

The lists are compiled from multiple sources (refer to [generate-iplists.yml](.github/workflows/generate-iplists.yml)) and are optimized by aggregating entries into CIDR blocks wherever possible, significantly reducing the total number of entries.

While this repository is public and open source, the lists are intended for personal use and may change at any time (lists may be renamed, removed, or added as needed). If you wish to use it then feel free to fork the repository and maintain your own version.

## services.json

[services.json](services.json) describes the known services and bots: which lists identify a vendor, and which user agents state what a request is for. It is maintained by hand. Run `go test .` after editing it.

### Sources

A source identifies **who** a request comes from, by IP address. Each source has an `id`, a display `name`, a `vendor`, a default `purpose`, and at least one of:

- `list`: a file in [lists/](lists/)
- `asn_names`: lowercase ASN organisation names

The `id` must be unique; the `name` need not be. A source is named after its vendor (`OpenAI`, `Microsoft`, `X`), so a vendor's lists share one name, unless the distinction matters: `Google Fetcher` keeps its own name because it includes fetches made on behalf of Google Cloud customers (App Engine, Apps Script, Cloud Tasks). Where the product is better known than the company and the vendor has one list, the product name is used (`Pingdom`, `Jetpack`).

A source's `purpose` applies when no agent decides otherwise. Single-purpose services (monitoring, webhooks, AI-only vendors) set it directly. Vendors that run several kinds of crawler from the same addresses (Google, Microsoft, Meta, Apple, DuckDuckGo, Yandex, Qwant) use `other`, and their agents set the purpose.

### Agents

An agent identifies **what** a request claims to be, by user agent. Each agent has a `token`, a `vendor`, a `purpose` and a list of `sources`.

- **Matching:** tokens match case-insensitively as whole words: the characters either side of the token must not be letters or digits. When several tokens match, the longest wins. A tie goes to the earlier entry in the file.
- **Verified:** the request's IP belongs to one of the agent's `sources`.
- **Fake:** the agent has `sources`, but the IP belongs to none of them.
- **Unverifiable:** the agent has no `sources` (`[]`), because its vendor publishes nothing to check against.

An agent's sources must belong to the same vendor as the agent. Google and DuckDuckGo send bots from any of their lists (for example Storebot-Google from Google's user-triggered fetcher ranges), so their agents list all of the vendor's sources. OpenAI and Perplexity keep each bot to its own list.

### Ignore

Some apps put bot names in their user agent so that websites serve them link previews, while the request comes from the user's own device. iMessage and Google Messages, for example, send `facebookexternalhit/1.1 Facebot Twitterbot/1.0`. Each `ignore` entry has a `match` and `notes`. The text a `match` covers (case-insensitive, anywhere in the string) names no agent; the rest of the user agent is still checked, so a bot name outside it is verified or fake as usual. A `match` must therefore cover every bot name the app adds.

### Purposes

`search`, `ai`, `ads`, `preview`, `monitoring`, `integration`, `archive` and `other`. The descriptions are in the file.

### Legacy files

`openai.txt` combines the GPTBot, OAI-SearchBot and ChatGPT-User lists. It is kept for Tripwire versions that predate `services.json`, which use the per-bot `openai-*.txt` lists instead.
