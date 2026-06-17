package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"os"
	"strings"
	"text/template"
	"time"
)

func main() {
	// 1. Enforce correct CLI usage
	if len(os.Args) < 3 {
		fmt.Println("Usage: template_engine <template_file> <json_file>")
		fmt.Println("Use '-' as the second argument to read JSON from stdin.")
		os.Exit(1)
	}

	funcMap := template.FuncMap{
		"upper": strings.ToUpper,
		"now": func(fmt ...string) string {
			layout := time.UnixDate

			if len(fmt) > 0 && fmt[0] != "" {
				layout = fmt[0]
			}

			return time.Now().Format(layout)
		},
		"env": func(key string) string {
			if value, ok := os.LookupEnv(key); ok {
				return value
			}
			return ""
		},
	}

	templatePath := os.Args[1]
	jsonSource := os.Args[2]

	// 2. Read the template file
	templateBytes, err := os.ReadFile(templatePath)
	if err != nil {
		log.Fatalf("Error reading template file: %v", err)
	}

	// 3. Determine JSON source (File vs Stdin)
	var jsonReader io.Reader
	if jsonSource == "-" {
		// Check if stdin actually has data waiting (non-blocking check)
		stat, _ := os.Stdin.Stat()
		if (stat.Mode() & os.ModeCharDevice) != 0 {
			log.Fatalf("Error: 'stdin' was specified (-), but no data was piped.")
		}
		jsonReader = os.Stdin
	} else {
		file, err := os.Open(jsonSource)
		if err != nil {
			log.Fatalf("Error opening JSON file: %v", err)
		}
		defer file.Close()
		jsonReader = file
	}

	// 4. Parse the JSON data straight from the reader
	var data map[string]any
	decoder := json.NewDecoder(jsonReader)
	if err := decoder.Decode(&data); err != nil {
		log.Fatalf("Error decoding JSON: %v", err)
	}

	// 5. Compile and execute the template
	tmpl, err := template.New("engine").Funcs(funcMap).Parse(string(templateBytes))
	if err != nil {
		log.Fatalf("Error compiling template: %v", err)
	}

	var output bytes.Buffer
	if err := tmpl.Execute(&output, data); err != nil {
		log.Fatalf("Error executing template: %v", err)
	}

	// 6. Print result
	fmt.Print(output.String())
}
