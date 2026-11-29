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
		Words:       brute.Words(config.Wordlist),
		Sources:     sources.Names(),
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
