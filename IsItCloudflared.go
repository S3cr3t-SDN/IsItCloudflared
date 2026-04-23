package main

import (
	"bufio"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"strings"
	"sync"
	"time"
)

// ANSI color codes for terminal output
const (
	ColorReset  = "\033[0m"
	ColorRed    = "\033[31m"
	ColorGreen  = "\033[32m"
	ColorYellow = "\033[33m"
	ColorCyan   = "\033[36m"
	ColorWhite  = "\033[37m"
)

// CloudflareIPRanges holds the CIDR ranges for Cloudflare
type CloudflareIPRanges struct {
	IPv4 []*net.IPNet
	IPv6 []*net.IPNet
	mu   sync.RWMutex
}

// Result represents the check result for a host
type Result struct {
	Hostname      string
	IsCloudflare  bool
	IPs           []net.IP
	CloudflareIPs []net.IP
	Error         error
}

// Stats holds summary statistics
type Stats struct {
	Total         int
	Cloudflare    int
	NotCloudflare int
	Errors        int
}

// Global variable to cache Cloudflare IP ranges
var cfRanges *CloudflareIPRanges

func init() {
	cfRanges = &CloudflareIPRanges{
		IPv4: make([]*net.IPNet, 0),
		IPv6: make([]*net.IPNet, 0),
	}
}

func main() {
	// Parse command-line arguments
	args := parseArgs()

	// Display banner
	printBanner()

	// Fetch Cloudflare IP ranges
	fmt.Printf("%s[*] Fetching Cloudflare IP ranges...%s\n", ColorCyan, ColorReset)
	if err := fetchCloudflareIPRanges(); err != nil {
		fmt.Printf("%s[!] Warning: Failed to fetch Cloudflare IP ranges: %v%s\n", ColorYellow, err, ColorReset)
		fmt.Printf("%s[*] Using built-in fallback IP ranges...%s\n", ColorCyan, ColorReset)
		loadFallbackRanges()
	}
	fmt.Printf("%s[+] Loaded %d IPv4 and %d IPv6 Cloudflare ranges%s\n",
		ColorGreen, len(cfRanges.IPv4), len(cfRanges.IPv6), ColorReset)

	// Collect hosts from input
	hosts, err := collectHosts(args)
	if err != nil {
		fmt.Printf("%s[!] Error collecting hosts: %v%s\n", ColorRed, err, ColorReset)
		os.Exit(1)
	}

	if len(hosts) == 0 {
		fmt.Printf("%s[!] No hosts to check. Use -host or -list argument.%s\n", ColorYellow, ColorReset)
		printUsage()
		os.Exit(1)
	}

	fmt.Printf("%s[*] Checking %d host(s)...%s\n\n", ColorCyan, len(hosts), ColorReset)

	// Process hosts
	results := processHosts(hosts, args.workers)

	// Display and save results
	stats := displayResults(results, args.output)

	// Display summary
	printSummary(stats, args.output)
}

// Args holds command-line arguments
type Args struct {
	host    string
	list    string
	output  string
	workers int
	verbose bool
}

func parseArgs() Args {
	var args Args

	// Simple argument parsing
	for i := 1; i < len(os.Args); i++ {
		arg := os.Args[i]
		switch arg {
		case "-h", "--help":
			printUsage()
			os.Exit(0)
		case "-host":
			if i+1 < len(os.Args) {
				args.host = os.Args[i+1]
				i++
			}
		case "-list":
			if i+1 < len(os.Args) {
				args.list = os.Args[i+1]
				i++
			}
		case "-o", "-output", "--output":
			if i+1 < len(os.Args) {
				args.output = os.Args[i+1]
				i++
			}
		case "-w", "-workers", "--workers":
			if i+1 < len(os.Args) {
				fmt.Sscanf(os.Args[i+1], "%d", &args.workers)
				i++
			}
		case "-v", "-verbose", "--verbose":
			args.verbose = true
		}
	}

	// Default workers
	if args.workers <= 0 {
		args.workers = 10
	}

	return args
}

func printUsage() {
	fmt.Println()
	fmt.Printf("%sIsItCloudflared - Check if hosts are behind Cloudflare%s\n\n", ColorCyan, ColorReset)
	fmt.Println("Usage:")
	fmt.Println("  IsItCloudflared -host <hostname>              Check a single host")
	fmt.Println("  IsItCloudflared -list <file.txt>               Check hosts from file")
	fmt.Println("  IsItCloudflared -host <host> -o output.txt     Save results to file")
	fmt.Println()
	fmt.Println("Options:")
	fmt.Println("  -h, --help              Show this help message")
	fmt.Println("  -host <hostname>        Single host or URL to check")
	fmt.Println("  -list <file>            File containing list of hosts/URLs")
	fmt.Println("  -o, -output <file>      Save results to output file")
	fmt.Println("  -w, -workers <num>      Number of concurrent workers (default: 10)")
	fmt.Println("  -v, -verbose            Show verbose output")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println("  IsItCloudflared -host example.com")
	fmt.Println("  IsItCloudflared -host https://example.com/path")
	fmt.Println("  IsItCloudflared -list hosts.txt -o results.txt")
	fmt.Println("  IsItCloudflared -list hosts.txt -workers 20 -verbose")
	fmt.Println()
}

func printBanner() {
	fmt.Println()
	fmt.Printf("%s╔═══════════════════════════════════════════════════════════╗%s\n", ColorCyan, ColorReset)
	fmt.Printf("%s║                     IsItCloudflared?                      ║%s\n", ColorCyan, ColorReset)
	fmt.Printf("%s║                     @ahmedy_tijani                        ║%s\n", ColorCyan, ColorReset)
	fmt.Printf("%s╚═══════════════════════════════════════════════════════════╝%s\n", ColorCyan, ColorReset)
	fmt.Println()
}

// extractHostname extracts hostname from URL or returns the input if it's already a hostname
func extractHostname(input string) string {
	input = strings.TrimSpace(input)
	if input == "" {
		return ""
	}

	// Add scheme if not present for URL parsing
	if !strings.HasPrefix(input, "http://") && !strings.HasPrefix(input, "https://") {
		input = "http://" + input
	}

	parsedURL, err := url.Parse(input)
	if err != nil {
		// If parsing fails, return the original input (minus scheme if we added it)
		return strings.TrimPrefix(strings.TrimPrefix(input, "http://"), "https://")
	}

	hostname := parsedURL.Hostname()
	if hostname == "" {
		return ""
	}

	return hostname
}

// fetchCloudflareIPRanges fetches Cloudflare IP ranges from official sources
func fetchCloudflareIPRanges() error {
	client := &http.Client{Timeout: 10 * time.Second}

	// Fetch IPv4 ranges
	ipv4Resp, err := client.Get("https://www.cloudflare.com/ips-v4")
	if err != nil {
		return fmt.Errorf("failed to fetch IPv4 ranges: %v", err)
	}
	defer ipv4Resp.Body.Close()

	ipv4Body, err := io.ReadAll(ipv4Resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read IPv4 response: %v", err)
	}

	// Fetch IPv6 ranges
	ipv6Resp, err := client.Get("https://www.cloudflare.com/ips-v6")
	if err != nil {
		return fmt.Errorf("failed to fetch IPv6 ranges: %v", err)
	}
	defer ipv6Resp.Body.Close()

	ipv6Body, err := io.ReadAll(ipv6Resp.Body)
	if err != nil {
		return fmt.Errorf("failed to read IPv6 response: %v", err)
	}

	// Parse and store IPv4 ranges
	cfRanges.mu.Lock()
	defer cfRanges.mu.Unlock()

	for _, cidr := range strings.Split(string(ipv4Body), "\n") {
		cidr = strings.TrimSpace(cidr)
		if cidr == "" {
			continue
		}
		_, ipNet, err := net.ParseCIDR(cidr)
		if err == nil {
			cfRanges.IPv4 = append(cfRanges.IPv4, ipNet)
		}
	}

	// Parse and store IPv6 ranges
	for _, cidr := range strings.Split(string(ipv6Body), "\n") {
		cidr = strings.TrimSpace(cidr)
		if cidr == "" {
			continue
		}
		_, ipNet, err := net.ParseCIDR(cidr)
		if err == nil {
			cfRanges.IPv6 = append(cfRanges.IPv6, ipNet)
		}
	}

	return nil
}

// loadFallbackRanges loads built-in Cloudflare IP ranges as fallback
func loadFallbackRanges() {
	fallbackIPv4 := []string{
		"173.245.48.0/20",
		"103.21.244.0/22",
		"103.22.200.0/22",
		"103.31.4.0/22",
		"141.101.64.0/18",
		"108.162.192.0/18",
		"190.93.240.0/20",
		"188.114.96.0/20",
		"197.234.240.0/22",
		"198.41.128.0/17",
		"162.158.0.0/15",
		"104.16.0.0/13",
		"104.24.0.0/14",
		"172.64.0.0/13",
		"131.0.72.0/22",
	}

	cfRanges.mu.Lock()
	defer cfRanges.mu.Unlock()

	for _, cidr := range fallbackIPv4 {
		_, ipNet, err := net.ParseCIDR(cidr)
		if err == nil {
			cfRanges.IPv4 = append(cfRanges.IPv4, ipNet)
		}
	}
}

// isCloudflareIP checks if an IP address belongs to Cloudflare
func isCloudflareIP(ip net.IP) bool {
	cfRanges.mu.RLock()
	defer cfRanges.mu.RUnlock()

	var ranges []*net.IPNet
	if ip.To4() != nil {
		ranges = cfRanges.IPv4
	} else {
		ranges = cfRanges.IPv6
	}

	for _, ipNet := range ranges {
		if ipNet.Contains(ip) {
			return true
		}
	}

	return false
}

// collectHosts collects hosts from command-line arguments
func collectHosts(args Args) ([]string, error) {
	var hosts []string
	seenHosts := make(map[string]bool)

	// Add single host if provided
	if args.host != "" {
		hostname := extractHostname(args.host)
		if hostname != "" && !seenHosts[hostname] {
			hosts = append(hosts, hostname)
			seenHosts[hostname] = true
		}
	}

	// Read hosts from file if provided
	if args.list != "" {
		file, err := os.Open(args.list)
		if err != nil {
			return nil, fmt.Errorf("failed to open file %s: %v", args.list, err)
		}
		defer file.Close()

		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			hostname := extractHostname(line)
			if hostname != "" && !seenHosts[hostname] {
				hosts = append(hosts, hostname)
				seenHosts[hostname] = true
			}
		}

		if err := scanner.Err(); err != nil {
			return nil, fmt.Errorf("error reading file %s: %v", args.list, err)
		}
	}

	return hosts, nil
}

// processHosts processes hosts concurrently
func processHosts(hosts []string, workers int) []Result {
	var results []Result
	var mu sync.Mutex
	var wg sync.WaitGroup

	// Create a channel for hosts
	hostChan := make(chan string, len(hosts))
	resultChan := make(chan Result, len(hosts))

	// Populate the host channel
	for _, host := range hosts {
		hostChan <- host
	}
	close(hostChan)

	// Start worker goroutines
	for i := 0; i < workers; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for host := range hostChan {
				result := checkHost(host)
				resultChan <- result
			}
		}()
	}

	// Wait for all workers to finish
	go func() {
		wg.Wait()
		close(resultChan)
	}()

	// Collect results
	for result := range resultChan {
		mu.Lock()
		results = append(results, result)
		mu.Unlock()
	}

	return results
}

// checkHost checks if a single host is behind Cloudflare
func checkHost(hostname string) Result {
	result := Result{
		Hostname: hostname,
	}

	// Resolve IP addresses
	ips, err := net.LookupIP(hostname)
	if err != nil {
		result.Error = fmt.Errorf("DNS lookup failed: %v", err)
		return result
	}

	result.IPs = ips

	// Check each IP
	for _, ip := range ips {
		if isCloudflareIP(ip) {
			result.IsCloudflare = true
			result.CloudflareIPs = append(result.CloudflareIPs, ip)
		}
	}

	return result
}

// displayResults displays results and optionally writes to file
func displayResults(results []Result, outputFile string) Stats {
	var stats Stats
	stats.Total = len(results)

	var outputWriter *bufio.Writer
	var outputFileHandle *os.File

	// Open output file if specified
	if outputFile != "" {
		var err error
		outputFileHandle, err = os.Create(outputFile)
		if err != nil {
			fmt.Printf("%s[!] Failed to create output file: %v%s\n", ColorRed, err, ColorReset)
		} else {
			outputWriter = bufio.NewWriter(outputFileHandle)
		}
	}

	// Print header
	header := fmt.Sprintf("%-40s %-15s %-15s", "HOSTNAME", "CLOUDFLARE", "IP(s)")
	fmt.Printf("%s%s%s\n", ColorWhite, header, ColorReset)
	fmt.Println(strings.Repeat("-", 100))

	if outputWriter != nil {
		outputWriter.WriteString(header + "\n")
		outputWriter.WriteString(strings.Repeat("-", 100) + "\n")
	}

	// Print each result
	for _, result := range results {
		var status string
		var statusColor string
		var ipStr string

		if result.Error != nil {
			status = "ERROR"
			statusColor = ColorYellow
			ipStr = result.Error.Error()
			stats.Errors++
		} else if result.IsCloudflare {
			status = "YES"
			statusColor = ColorGreen
			if len(result.CloudflareIPs) > 0 {
				ipStr = result.CloudflareIPs[0].String()
				if len(result.CloudflareIPs) > 1 {
					ipStr += fmt.Sprintf(" (+%d more)", len(result.CloudflareIPs)-1)
				}
			}
			stats.Cloudflare++
		} else {
			status = "NO"
			statusColor = ColorRed
			if len(result.IPs) > 0 {
				ipStr = result.IPs[0].String()
				if len(result.IPs) > 1 {
					ipStr += fmt.Sprintf(" (+%d more)", len(result.IPs)-1)
				}
			}
			stats.NotCloudflare++
		}

		// Truncate hostname if too long
		hostname := result.Hostname
		if len(hostname) > 38 {
			hostname = hostname[:35] + "..."
		}

		fmt.Printf("%-40s %s%-15s%s %s\n",
			hostname, statusColor, status, ColorReset, ipStr)

		if outputWriter != nil {
			outputWriter.WriteString(fmt.Sprintf("%-40s %-15s %s\n", hostname, status, ipStr))
		}
	}

	fmt.Println()

	if outputWriter != nil {
		outputWriter.Flush()
	}
	if outputFileHandle != nil {
		outputFileHandle.Close()
	}

	return stats
}

// printSummary prints the summary statistics
func printSummary(stats Stats, outputFile string) {
	fmt.Println(strings.Repeat("=", 50))
	fmt.Printf("%sSUMMARY%s\n", ColorCyan, ColorReset)
	fmt.Println(strings.Repeat("=", 50))
	fmt.Printf("  Total Hosts:     %d\n", stats.Total)
	fmt.Printf("  %sCloudflare:      %d%s\n", ColorGreen, stats.Cloudflare, ColorReset)
	fmt.Printf("  %sNot Cloudflare:  %d%s\n", ColorRed, stats.NotCloudflare, ColorReset)
	if stats.Errors > 0 {
		fmt.Printf("  %sErrors:         %d%s\n", ColorYellow, stats.Errors, ColorReset)
	}
	fmt.Println(strings.Repeat("=", 50))

	if outputFile != "" {
		fmt.Printf("%s[+] Results saved to: %s%s\n", ColorGreen, outputFile, ColorReset)
	}
}
