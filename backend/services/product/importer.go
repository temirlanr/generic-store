// Package main — this file implements the dataset importer.
// It reads the Kaggle Online Retail .xlsx file, parses both sheets,
// and inserts the data into the product_db database.
//
// Expected .xlsx format:
//   - Sheet 1: "Year 2009-2010"
//   - Sheet 2: "Year 2010-2011"
//   - Columns: Invoice, StockCode, Description, Quantity, InvoiceDate, Price, Customer ID, Country
package main

import (
	"context"
	"fmt"
	"log"
	"strconv"
	"strings"

	// excelize is a popular Go library for reading/writing Excel (.xlsx) files
	"github.com/xuri/excelize/v2"
)

// DatasetImporter reads the Kaggle retail dataset and loads it into the database.
// It processes each sheet row by row, extracting product and invoice data.
type DatasetImporter struct {
	repo *ProductRepository // Repository for database operations
}

// NewDatasetImporter creates a DatasetImporter with the given repository.
func NewDatasetImporter(repo *ProductRepository) *DatasetImporter {
	return &DatasetImporter{repo: repo}
}

// Import reads the .xlsx file at the given path and imports its data.
// It processes both sheets and returns counts of imported records.
//
// Parameters:
//   - filePath: absolute path to the .xlsx file
//
// Returns:
//   - productsCount: number of unique products imported/updated
//   - invoicesCount: number of invoice records stored
//   - error: any error that occurred during import
func (d *DatasetImporter) Import(ctx context.Context, filePath string) (int, int, error) {
	// Open the Excel file for reading
	f, err := excelize.OpenFile(filePath)
	if err != nil {
		return 0, 0, fmt.Errorf("failed to open Excel file: %w", err)
	}
	// Ensure the file is closed when we're done
	defer f.Close()

	// Ensure the unique index exists for UPSERT operations.
	// This allows us to INSERT ... ON CONFLICT to update existing products.
	if err := d.repo.CreateUniqueStockCodeIndex(ctx); err != nil {
		log.Printf("Warning: could not create unique index (may already exist): %v", err)
	}

	// Define the sheet names we expect in the Kaggle dataset
	sheetNames := []string{"Year 2009-2010", "Year 2010-2011"}

	// Track unique products by stock code to count distinct products
	uniqueProducts := make(map[string]bool)
	totalInvoices := 0

	// Process each sheet in the workbook
	for _, sheetName := range sheetNames {
		log.Printf("Processing sheet: %s", sheetName)

		// GetRows returns all rows in the sheet as a 2D string slice.
		// Each row is a slice of cell values as strings.
		rows, err := f.GetRows(sheetName)
		if err != nil {
			log.Printf("Warning: could not read sheet '%s': %v", sheetName, err)
			continue // Skip this sheet but continue with others
		}

		// Skip if the sheet is empty or has only the header row
		if len(rows) <= 1 {
			log.Printf("Sheet '%s' is empty, skipping", sheetName)
			continue
		}

		// Process each data row (skip row 0 which is the header)
		for i, row := range rows {
			if i == 0 {
				continue // Skip the header row
			}

			// Parse the row into structured data.
			// The row must have at least 8 columns matching the expected schema.
			record, err := parseRow(row)
			if err != nil {
				// Log and skip invalid rows instead of aborting the entire import
				log.Printf("Skipping row %d in '%s': %v", i+1, sheetName, err)
				continue
			}

			// Skip rows with negative quantities (returns/refunds in the dataset)
			if record.Quantity <= 0 {
				continue
			}

			// Upsert the product: insert if new, update if stock_code exists
			if err := d.repo.UpsertProductByStockCode(
				ctx,
				record.StockCode,
				record.Description,
				record.Price,
				record.Quantity,
			); err != nil {
				log.Printf("Error upserting product (stock_code=%s): %v", record.StockCode, err)
				continue
			}

			// Track unique products
			uniqueProducts[record.StockCode] = true

			// Store the raw invoice record for historical analysis
			if err := d.repo.InsertInvoice(
				ctx,
				record.Invoice,
				record.StockCode,
				record.Description,
				record.Quantity,
				record.InvoiceDate,
				record.Price,
				record.CustomerID,
				record.Country,
			); err != nil {
				log.Printf("Error inserting invoice row %d: %v", i+1, err)
				continue
			}

			totalInvoices++

			// Log progress every 5000 rows to show the import is working
			if totalInvoices%5000 == 0 {
				log.Printf("Processed %d invoice records...", totalInvoices)
			}
		}
	}

	log.Printf("Import complete: %d unique products, %d invoice records", len(uniqueProducts), totalInvoices)
	return len(uniqueProducts), totalInvoices, nil
}

// invoiceRecord holds the parsed data from a single row of the dataset.
type invoiceRecord struct {
	Invoice     string  // Invoice number (can contain letters like "C" prefix for cancellations)
	StockCode   string  // Product stock/SKU code
	Description string  // Product description
	Quantity    int     // Quantity in this transaction
	InvoiceDate string  // Date and time of the transaction
	Price       float64 // Unit price
	CustomerID  int     // Customer identifier
	Country     string  // Customer's country
}

// parseRow converts a raw Excel row (slice of strings) into an invoiceRecord.
// It handles type conversions and provides meaningful error messages.
func parseRow(row []string) (*invoiceRecord, error) {
	// Ensure we have enough columns (the dataset has 8 columns)
	if len(row) < 8 {
		return nil, fmt.Errorf("expected at least 8 columns, got %d", len(row))
	}

	// Parse Invoice (column 0) — kept as string because some invoices
	// have letter prefixes (e.g., "C" for cancelled)
	invoice := strings.TrimSpace(row[0])
	if invoice == "" {
		return nil, fmt.Errorf("empty invoice number")
	}

	// Parse StockCode (column 1)
	stockCode := strings.TrimSpace(row[1])
	if stockCode == "" {
		return nil, fmt.Errorf("empty stock code")
	}

	// Parse Description (column 2) — may be empty for some records
	description := strings.TrimSpace(row[2])

	// Parse Quantity (column 3) — integer value
	quantity, err := strconv.Atoi(strings.TrimSpace(row[3]))
	if err != nil {
		// Try parsing as float first (Excel sometimes stores integers as decimals)
		qFloat, err2 := strconv.ParseFloat(strings.TrimSpace(row[3]), 64)
		if err2 != nil {
			return nil, fmt.Errorf("invalid quantity '%s': %v", row[3], err)
		}
		quantity = int(qFloat)
	}

	// Parse InvoiceDate (column 4) — kept as string, stored as-is
	invoiceDate := strings.TrimSpace(row[4])

	// Parse Price (column 5) — decimal value
	price, err := strconv.ParseFloat(strings.TrimSpace(row[5]), 64)
	if err != nil {
		return nil, fmt.Errorf("invalid price '%s': %v", row[5], err)
	}

	// Parse CustomerID (column 6) — integer, may be empty/missing
	customerID := 0
	if strings.TrimSpace(row[6]) != "" {
		// Try parsing as float first since Excel may store as decimal
		cidFloat, err := strconv.ParseFloat(strings.TrimSpace(row[6]), 64)
		if err == nil {
			customerID = int(cidFloat)
		}
	}

	// Parse Country (column 7)
	country := strings.TrimSpace(row[7])

	return &invoiceRecord{
		Invoice:     invoice,
		StockCode:   stockCode,
		Description: description,
		Quantity:    quantity,
		InvoiceDate: invoiceDate,
		Price:       price,
		CustomerID:  customerID,
		Country:     country,
	}, nil
}
