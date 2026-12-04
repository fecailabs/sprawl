# sprawl

```
                                   __
   _________  _________ __      __/ /
 / ___/ __ \/ ___/ __ `/ | /| / / /
 (__  ) /_/ / /  / /_/ /| |/ |/ / /
/____/ .___/_/   \__,_/ |__/|__/_/
    /_/

                   github.com/fecailabs
```

sprawl maps the subdomains of a domain. It pulls names from certificate transparency and
passive sources, brute-forces more with a wordlist, resolves everything concurrently, and
filters out wildcard noise — giving you the live attack surface in one pass. Written in Go,
it ships as one static binary and runs keyless.

## Installation

Requires Go 1.23 or newer.

```bash
git clone https://github.com/fecailabs/sprawl
cd sprawl
go build -o sprawl .
```

Or:

```bash
go install github.com/fecailabs/sprawl@latest
```

## Usage

Enumerate a domain (passive sources, brute-force and resolution):

```bash
sprawl example.com
```

Show the resolved IP addresses:

```bash
sprawl example.com -ip
```

Passive only, as JSON:

```bash
sprawl example.com --no-brute -json -o subs.json
```

Use a custom wordlist and specific resolvers:

```bash
sprawl example.com -w words.txt -r 1.1.1.1,8.8.8.8 -c 400
```

List discovered names without resolving:

```bash
sprawl example.com --no-resolve
```

## Options

| Option | Description |
|--------|-------------|
| `DOMAIN...` | One or more domains |
| `--no-passive` | Skip passive sources |
| `--no-brute` | Skip DNS brute-force |
| `--no-resolve` | List discovered names without resolving |
| `--recursive` | Brute-force under discovered subdomains |
| `--depth <N>` | Maximum recursion depth when `--recursive` is set (default: 1) |
| `--permute` | Generate and resolve permutations of discovered subdomains |
| `--probe` | Send an HTTP request to each resolved host and record status and title |
| `-w <FILE>` | Custom brute-force wordlist |
| `--keys <FILE>` | API keys file for keyed sources (`name: key` per line) |
| `-r <LIST>` | Comma-separated DNS resolvers (default: public resolvers) |
| `--trusted <LIST>` | Trusted resolvers that re-confirm each hit; unconfirmed names are dropped |
| `-c <N>` | Concurrent resolutions (default: 200) |
| `-t <MS>` | DNS timeout in milliseconds (default: 3000) |
| `-ip` | Show resolved IP addresses |
| `-json` | Write results as JSON |
| `-o <FILE>` | Write output to a file |
| `-nc` | Disable coloured output |
| `-q` | Suppress the banner |
| `-version` | Print the version and exit |

## Sources

Passive discovery uses crt.sh, crt.name, CertSpotter, Subdomain Center, HackerTarget, RapidDNS,
Anubis, AlienVault OTX and urlscan — all keyless. With a keys file (`--keys`) or the
`SECURITYTRAILS_KEY` and `VIRUSTOTAL_KEY` environment variables, sprawl also queries
SecurityTrails and VirusTotal. Brute-force uses a built-in wordlist, or your own with `-w`, and
with `--recursive` it brute-forces under each discovered subdomain; `--permute` mutates found
names (affixes and numeric neighbours) to reach siblings. Resolution runs against a default set
of public resolvers unless you pass `-r`; a random label is resolved first to detect wildcard
DNS and drop names that only match it. `--probe` then requests each live host over HTTPS and
HTTP and records its status code and page title.

A keys file looks like:

```
securitytrails: your-key
virustotal: your-key
```

## Legal notice

sprawl is intended for authorised security testing, bug bounty programs and educational
use only. Enumerate and resolve only domains you own or are explicitly permitted to assess.

## License

MIT. See [LICENSE](LICENSE).
