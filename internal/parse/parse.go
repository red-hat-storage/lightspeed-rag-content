package parse

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"time"
)

// credentialLine matches a documentation line that assigns a credential.
// The value is replaced when it looks like a real token rather than a placeholder.
var credentialLine = regexp.MustCompile(`(?i)^(\s*(?:password|passwd|aws_secret_access_key|aws_access_key_id|secret_access_key|access_key_id)\s*[:=]\s*)(.*)$`)

// secretToken matches a single token that a secret scanner treats as a key.
var secretToken = regexp.MustCompile(`^[A-Za-z0-9+/=._-]{12,}$`)

const docsBaseURL = "https://docs.redhat.com/en/documentation/red_hat_openshift_data_foundation"

// ParsePDFBytes converts PDF bytes into markdown text using the liteparse CLI.
// It pipes the bytes via stdin to avoid temporary files.
func ParsePDFBytes(pdfBytes []byte) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "lit", "parse", "--format", "markdown", "--no-ocr", "-")

	var stdout, stderr bytes.Buffer
	cmd.Stdin = bytes.NewReader(pdfBytes)
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("liteparse error: %w, stderr: %s", err, stderr.String())
	}

	return stdout.String(), nil
}

// metadata returns YAML front matter for a parsed document.
func metadata(name, version string) string {
	documentURL := fmt.Sprintf(
		"%s/%s/html-single/%s",
		docsBaseURL,
		version,
		name,
	)

	title := strings.ReplaceAll(name, "_", " ")

	return fmt.Sprintf(`---
title: "%s"
url: "%s"
source_file: "%s.pdf"
version: "%s"
chapter: "%s"
---

`, title, documentURL, name, version, name)
}

// Run parses all PDFs in downloads/<version>/ and writes
// markdown with metadata to parsed/<version>/.
func Run(version string) error {
	inputDir := filepath.Join("downloads", version)
	outputDir := filepath.Join("parsed", version)

	if err := os.MkdirAll(outputDir, 0755); err != nil {
		return fmt.Errorf("creating output dir: %w", err)
	}

	pdfs, err := filepath.Glob(filepath.Join(inputDir, "*.pdf"))
	if err != nil {
		return fmt.Errorf("listing PDFs: %w", err)
	}

	if len(pdfs) == 0 {
		return fmt.Errorf("no PDFs found in %s", inputDir)
	}

	fmt.Printf("Parsing %d PDFs from %s\n\n", len(pdfs), inputDir)

	parsed := 0
	failed := 0

	for i, pdf := range pdfs {
		name := strings.TrimSuffix(filepath.Base(pdf), ".pdf")
		outPath := filepath.Join(outputDir, name+".md")

		fmt.Printf("[%d/%d] %s\n", i+1, len(pdfs), name)

		pdfBytes, err := os.ReadFile(pdf)
		if err != nil {
			fmt.Printf("  Failed to read: %v\n", err)
			failed++
			continue
		}

		text, err := ParsePDFBytes(pdfBytes)
		if err != nil {
			fmt.Printf("  Failed to parse: %v\n", err)
			failed++
			continue
		}

		content := metadata(name, version) + RedactSecrets(text)

		if err := os.WriteFile(outPath, []byte(content), 0644); err != nil {
			fmt.Printf("  Failed to write: %v\n", err)
			failed++
			continue
		}

		fmt.Printf("  → %s (%d bytes)\n", outPath, len(content))
		parsed++
	}

	fmt.Println("\n========== Parse Summary ==========")
	fmt.Println("Version:", version)
	fmt.Println("Parsed:", parsed)
	fmt.Println("Failed:", failed)
	fmt.Println("Output:", outputDir)

	if failed > 0 {
		return fmt.Errorf("%d files failed to parse", failed)
	}

	return nil
}

// RedactSecrets replaces sample passwords and cloud keys in parsed documentation.
// Placeholders such as <aws-access-key-id>, ***, and $VARIABLE are left as written.
func RedactSecrets(text string) string {
	lines := strings.Split(text, "\n")
	for i, line := range lines {
		match := credentialLine.FindStringSubmatch(line)
		if match == nil {
			continue
		}

		value := strings.TrimSpace(match[2])
		if value == "" {
			if i+1 < len(lines) {
				next := strings.TrimSpace(lines[i+1])
				if looksLikeSecret(next) {
					lines[i+1] = strings.Replace(lines[i+1], next, "<redacted>", 1)
				}
			}
			continue
		}

		first, rest, _ := strings.Cut(value, " ")
		if !looksLikeSecret(first) {
			continue
		}
		lines[i] = match[1] + "<redacted>"
		if rest != "" {
			lines[i] += " " + rest
		}
	}
	return strings.Join(lines, "\n")
}

func looksLikeSecret(value string) bool {
	if value == "" || strings.HasPrefix(value, "<") || strings.HasPrefix(value, "$") || strings.Contains(value, "***") {
		return false
	}
	if !secretToken.MatchString(value) {
		return false
	}
	hasLetter := strings.ContainsAny(value, "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz")
	hasDigit := strings.ContainsAny(value, "0123456789")
	return hasLetter && hasDigit
}

// RedactDirectory rewrites parsed markdown that was produced before redaction existed.
func RedactDirectory(dir string) error {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return fmt.Errorf("reading %s: %w", dir, err)
	}
	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".md") {
			continue
		}
		path := filepath.Join(dir, entry.Name())
		body, err := os.ReadFile(path)
		if err != nil {
			return fmt.Errorf("reading %s: %w", path, err)
		}
		redacted := RedactSecrets(string(body))
		if redacted == string(body) {
			continue
		}
		if err := os.WriteFile(path, []byte(redacted), 0644); err != nil {
			return fmt.Errorf("writing %s: %w", path, err)
		}
	}
	return nil
}
