package main

import (
	"flag"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/joho/godotenv"
	"github.com/jung-kurt/gofpdf"
)

func main() {
	// Define flags
	err := godotenv.Load()
	if err != nil {
		log.Println("⚠️  No .env file found, proceeding with system environment variables")
	}
	company := flag.String("c", "Hiring Manager", "Company name")
	role := flag.String("r", "Software Engineer", "Role/Designation")
	location := flag.String("l", "Remote", "Location")
	number := flag.String("n", "000-000-0000", "Phone number")
	output := flag.String("o", "", "Output file (optional)")

	flag.Parse()

	// Read template
	templateBytes, err := os.ReadFile("template.txt")
	if err != nil {
		log.Fatalf("❌ Failed to read template: %v", err)
	}

	if *location == "t" {
		*location = "Toronto, ON, Canada"
		*number = os.Getenv("CONTACT_CANADA")
	} else {
		*location = "Mumbai, MH, India"
		*number = os.Getenv("CONTACT")
	}

	date := time.Now().Format("January 2, 2006")

	text := string(templateBytes)
	text = strings.ReplaceAll(text, "{COMPANY}", *company)
	text = strings.ReplaceAll(text, "{ROLE}", *role)
	text = strings.ReplaceAll(text, "{LOCATION}", *location)
	text = strings.ReplaceAll(text, "{CONTACT}", *number)
	text = strings.ReplaceAll(text, "{DATE}", date)
	text = strings.ReplaceAll(text, "{EMAIL}", os.Getenv("EMAIL"))

	homeDir, err := os.UserHomeDir()
	if err != nil {
		log.Fatalf("❌ Failed to get user home directory: %v", err)
	}

	path := filepath.Join(homeDir, os.Getenv("OUTPUT_PATH"))

	// Determine output path
	outputFile := *output
	if outputFile == "" {
		safeRole := strings.ReplaceAll(*role, " ", "_")
		safeRole = strings.ReplaceAll(safeRole, "/", "_")
		outputFile = fmt.Sprintf(path+"/%s.pdf", safeRole)
	}

	// Ensure output directory exists
	os.MkdirAll(filepath.Dir(outputFile), os.ModePerm)

	// Generate PDF
	createPDF(text, outputFile)
	fmt.Println(path)
	fmt.Printf("✅ Cover letter generated \n")
}

func createPDF(content, outputFile string) {
	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetMargins(20, 20, 20)
	pdf.AddPage()
	pdf.SetFont("Times", "", 12)

	lines := strings.Split(content, "\n")
	for _, line := range lines {
		pdf.MultiCell(0, 8, line, "", "L", false)
		pdf.Ln(4)
	}

	err := pdf.OutputFileAndClose(outputFile)
	if err != nil {
		log.Fatalf("❌ Failed to save PDF: %v", err)
	}
}
