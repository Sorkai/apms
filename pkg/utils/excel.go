package utils

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// OrderItemRow represents one row parsed from the Excel upload.
type OrderItemRow struct {
	PanelTypeID string
	Quantity    int
}

// ParseOrderItemRows reads the first sheet and extracts panel_type_id + quantity pairs.
func ParseOrderItemRows(reader io.Reader) ([]OrderItemRow, error) {
	f, err := excelize.OpenReader(reader)
	if err != nil {
		return nil, fmt.Errorf("excel: open file: %w", err)
	}
	defer func() { _ = f.Close() }()

	sheet := f.GetSheetName(0)
	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, fmt.Errorf("excel: get rows: %w", err)
	}

	var result []OrderItemRow
	for idx, row := range rows {
		if idx == 0 {
			// Assume header row.
			continue
		}
		if len(row) < 2 {
			continue
		}
		panelTypeID := strings.TrimSpace(row[0])
		qtyStr := strings.TrimSpace(row[1])
		if panelTypeID == "" || qtyStr == "" {
			continue
		}
		qty, err := strconv.Atoi(qtyStr)
		if err != nil {
			return nil, fmt.Errorf("excel: row %d quantity invalid: %w", idx+1, err)
		}
		result = append(result, OrderItemRow{PanelTypeID: panelTypeID, Quantity: qty})
	}
	return result, nil
}
