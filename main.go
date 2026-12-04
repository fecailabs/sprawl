package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/fecailabs/sprawl/internal/banner"
	"github.com/fecailabs/sprawl/internal/brute"
	"github.com/fecailabs/sprawl/internal/cli"
	"github.com/fecailabs/sprawl/internal/enum"
	"github.com/fecailabs/sprawl/internal/output"
	"github.com/fecailabs/sprawl/internal/sources"
)

const version = "0.1.0"

func main() {
	config, err := cli.Parse(os.Args[1:])
	if err != nil {
		os.Exit(2)
	}

	if config.Version {
		fmt.Println(version)
		return
	}

	color := !config.NoColor && os.Getenv("NO_COLOR") == ""
	if !config.Quiet {
		fmt.Fprintln(os.Stderr, banner.Render(version, color))
	}

	if len(config.Domains) == 0 {
		fmt.Fprintln(os.Stderr, "error: provide at least one domain")
		os.Exit(2)
	}

	resolvers := config.Resolverlist()
	if len(resolvers) == 0 {
		resolvers = []string{"1.1.1.1", "8.8.8.8", "9.9.9.9"}
	}
	httpClient := &http.Client{Timeout: 60 * time.Second}
	options := enum.Options{
		Passive:     !config.NoPassive,
		Brute:       !config.NoBrute,
		Resolve:     !config.NoResolve,
		Recursive:   config.Recursive,
		Permute:     config.Permute,
		Probe:       config.Probe,
		Depth:       config.Depth,
		Concurrency: config.Concurrency,
		Timeout:     time.Duration(config.Timeout) * time.Millisecond,
		Resolvers:   resolvers,
		Trusted:     config.Trustedlist(),
		Words:       brute.Words(config.Wordlist),
		Sources:     sources.Names(),
		Keys:        loadKeys(config.Keys),
	}

	writer := os.Stdout
	if config.Output != "" {
		file, createErr := os.Create(config.Output)
		if createErr != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", createErr)
			os.Exit(1)
		}
		defer file.Close()
		writer = file
	}

	ctx := context.Background()
	var all []enum.Result
	for _, raw := range config.Domains {
		domain := strings.TrimSpace(strings.ToLower(strings.TrimPrefix(raw, "*.")))
		if domain == "" {
			continue
		}
		if !config.Quiet {
			fmt.Fprintf(os.Stderr, "[*] enumerating %s\n", domain)
		}
		all = append(all, enum.Run(ctx, httpClient, domain, options)...)
	}

	if config.JSON {
		if writeErr := output.WriteJSON(writer, all); writeErr != nil {
			fmt.Fprintf(os.Stderr, "error: %v\n", writeErr)
			os.Exit(1)
		}
		return
	}
	output.PrintNormal(writer, all, config.ShowIP, color && config.Output == "")
}

func loadKeys(path string) map[string]string {
	keys := make(map[string]string)
	if value := os.Getenv("SECURITYTRAILS_KEY"); value != "" {
		keys["securitytrails"] = value
	}
	if value := os.Getenv("VIRUSTOTAL_KEY"); value != "" {
		keys["virustotal"] = value
	}
	if path == "" {
		return keys
	}
	data, err := os.ReadFile(path)
	if err != nil {
		return keys
	}
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		separator := strings.IndexAny(line, ":=")
		if separator < 0 {
			continue
		}
		name := strings.TrimSpace(line[:separator])
		value := strings.TrimSpace(line[separator+1:])
		if name != "" && value != "" {
			keys[name] = value
		}
	}
	return keys
}
