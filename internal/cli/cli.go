package cli

import (
	"flag"
	"strings"
)

type Config struct {
	Domains     []string
	NoPassive   bool
	NoBrute     bool
	NoResolve   bool
	Recursive   bool
	Permute     bool
	Probe       bool
	Depth       int
	Wordlist    string
	Keys        string
	Resolvers   string
	Trusted     string
	Concurrency int
	Timeout     int
	ShowIP      bool
	JSON        bool
	Output      string
	NoColor     bool
	Quiet       bool
	Version     bool
}

func Parse(args []string) (*Config, error) {
	set := flag.NewFlagSet("sprawl", flag.ContinueOnError)
	config := &Config{}
	set.BoolVar(&config.NoPassive, "no-passive", false, "skip passive sources")
	set.BoolVar(&config.NoBrute, "no-brute", false, "skip DNS brute-force")
	set.BoolVar(&config.NoResolve, "no-resolve", false, "do not resolve, list discovered names only")
	set.BoolVar(&config.Recursive, "recursive", false, "brute-force under discovered subdomains")
	set.BoolVar(&config.Permute, "permute", false, "generate and resolve permutations of discovered subdomains")
	set.BoolVar(&config.Probe, "probe", false, "send an HTTP request to each resolved host and record status and title")
	set.IntVar(&config.Depth, "depth", 1, "maximum recursion depth when --recursive is set")
	set.StringVar(&config.Wordlist, "w", "", "custom brute-force wordlist")
	set.StringVar(&config.Keys, "keys", "", "API keys file for keyed sources (name: key per line)")
	set.StringVar(&config.Resolvers, "r", "", "comma-separated DNS resolvers")
	set.StringVar(&config.Trusted, "trusted", "", "comma-separated trusted resolvers that re-confirm each hit")
	set.IntVar(&config.Concurrency, "c", 200, "concurrent resolutions")
	set.IntVar(&config.Timeout, "t", 3000, "DNS timeout in milliseconds")
	set.BoolVar(&config.ShowIP, "ip", false, "show resolved IP addresses")
	set.BoolVar(&config.JSON, "json", false, "write results as JSON")
	set.StringVar(&config.Output, "o", "", "write output to a file")
	set.BoolVar(&config.NoColor, "nc", false, "disable coloured output")
	set.BoolVar(&config.Quiet, "q", false, "suppress the banner")
	set.BoolVar(&config.Version, "version", false, "print the version and exit")

	flagArgs, domains := partition(args)
	if err := set.Parse(flagArgs); err != nil {
		return nil, err
	}
	config.Domains = append(domains, set.Args()...)
	return config, nil
}

func partition(args []string) ([]string, []string) {
	valueFlags := map[string]bool{"w": true, "r": true, "trusted": true, "c": true, "t": true, "o": true, "depth": true, "keys": true}
	var flagArgs []string
	var domains []string
	for index := 0; index < len(args); index++ {
		token := args[index]
		if strings.HasPrefix(token, "-") && token != "-" {
			flagArgs = append(flagArgs, token)
			name := strings.TrimLeft(token, "-")
			if !strings.Contains(name, "=") && valueFlags[name] && index+1 < len(args) {
				index++
				flagArgs = append(flagArgs, args[index])
			}
			continue
		}
		domains = append(domains, token)
	}
	return flagArgs, domains
}

func (c *Config) Resolverlist() []string {
	return splitList(c.Resolvers)
}

func (c *Config) Trustedlist() []string {
	return splitList(c.Trusted)
}

func splitList(spec string) []string {
	if strings.TrimSpace(spec) == "" {
		return nil
	}
	var out []string
	for _, item := range strings.Split(spec, ",") {
		item = strings.TrimSpace(item)
		if item != "" {
			out = append(out, item)
		}
	}
	return out
}
