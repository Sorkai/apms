package utils

import (
	"fmt"
	"io"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"
)

// OrderItemRow 表示今Excel上传中解析的一行
type OrderItemRow struct {
	PanelTypeID string
	Quantity    int
}

// ParseOrderItemRows 读取第一个工作表并提取panel_type_id + quantity对
func ParseOrderItemRows(reader io.Reader) ([]OrderItemRow, error) {
	f, err := excelize.OpenReader(reader)
	if err != nil {
		return nil, fmt.Errorf("Excel: 打开文件失败: %w", err)
	}
	defer func() { _ = f.Close() }()

	sheet := f.GetSheetName(0)
	rows, err := f.GetRows(sheet)
	if err != nil {
		return nil, fmt.Errorf("Excel: 获取行失败: %w", err)
	}

	var result []OrderItemRow
	for idx, row := range rows {
		if idx == 0 {
			// 假设为表头行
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
			return nil, fmt.Errorf("Excel: 第%d行数量无效: %w", idx+1, err)
		}
		result = append(result, OrderItemRow{PanelTypeID: panelTypeID, Quantity: qty})
	}
	return result, nil
}
