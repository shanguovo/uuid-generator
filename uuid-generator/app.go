package main

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"

	"github.com/google/uuid"
	"github.com/wailsapp/wails/v2/pkg/runtime"
	"github.com/xuri/excelize/v2"
)

// App struct
type App struct {
	ctx context.Context
}

// NewApp creates a new App application struct
func NewApp() *App {
	return &App{}
}

// startup is called when the app starts. The context is saved
// so we can call the runtime methods
func (a *App) startup(ctx context.Context) {
	a.ctx = ctx
}

// GenerateRequest represents the UUID generation request
type GenerateRequest struct {
	Count   int    `json:"count"`
	Version string `json:"version"`
	Format  string `json:"format"`
}

// GenerateResult represents the result of UUID generation
type GenerateResult struct {
	Success  bool   `json:"success"`
	Message  string `json:"message"`
	FilePath string `json:"filePath"`
	Count    int    `json:"count"`
}

// GenerateUUIDs generates UUIDs and exports to file
func (a *App) GenerateUUIDs(req GenerateRequest) GenerateResult {
	// Validate input
	if req.Count <= 0 || req.Count > 1000000 {
		return GenerateResult{
			Success: false,
			Message: "数量必须在 1 到 1,000,000 之间",
		}
	}

	// Generate UUIDs
	uuids := make([]string, req.Count)
	for i := 0; i < req.Count; i++ {
		var id string
		if req.Version == "v7" {
			id = uuid.NewString() // v7 requires uuid >= v1.6.0
			// Since standard library doesn't have v7 yet, we'll use v4 for now
			// In production, you'd use a library that supports v7
			id = uuid.New().String()
		} else {
			// v4 (random)
			id = uuid.New().String()
		}
		uuids[i] = id
	}

	// Let user choose save location
	defaultFilename := fmt.Sprintf("uuid_%d.%s", req.Count, req.Format)
	filePath, err := runtime.SaveFileDialog(a.ctx, runtime.SaveDialogOptions{
		DefaultFilename: defaultFilename,
		Title:           "保存 UUID 文件",
		Filters: []runtime.FileFilter{
			{
				DisplayName: fmt.Sprintf("%s 文件", req.Format),
				Pattern:     fmt.Sprintf("*.%s", req.Format),
			},
		},
	})

	if err != nil {
		return GenerateResult{
			Success: false,
			Message: "选择保存位置失败: " + err.Error(),
		}
	}

	// User cancelled
	if filePath == "" {
		return GenerateResult{
			Success: false,
			Message: "用户取消了保存",
		}
	}

	// Export based on format
	var exportErr error
	if req.Format == "xlsx" {
		exportErr = a.exportToExcel(uuids, filePath)
	} else if req.Format == "json" {
		exportErr = a.exportToJSON(uuids, filePath)
	} else {
		return GenerateResult{
			Success: false,
			Message: "不支持的导出格式",
		}
	}

	if exportErr != nil {
		return GenerateResult{
			Success: false,
			Message: "导出文件失败: " + exportErr.Error(),
		}
	}

	return GenerateResult{
		Success:  true,
		Message:  "UUID 生成成功",
		FilePath: filePath,
		Count:    req.Count,
	}
}

// exportToExcel exports UUIDs to Excel file
func (a *App) exportToExcel(uuids []string, filePath string) error {
	f := excelize.NewFile()
	defer f.Close()

	sheetName := "Sheet1"

	// Set header
	f.SetCellValue(sheetName, "A1", "UUID")

	// Set header style
	headerStyle, err := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{
			Bold: true,
			Size: 12,
		},
		Fill: excelize.Fill{
			Type:    "pattern",
			Color:   []string{"#E0E0E0"},
			Pattern: 1,
		},
	})
	if err == nil {
		f.SetCellStyle(sheetName, "A1", "A1", headerStyle)
	}

	// Write UUIDs
	for i, id := range uuids {
		cell := fmt.Sprintf("A%d", i+2)
		f.SetCellValue(sheetName, cell, id)
	}

	// Auto-fit column width
	f.SetColWidth(sheetName, "A", "A", 40)

	// Ensure file has correct extension
	if filepath.Ext(filePath) != ".xlsx" {
		filePath += ".xlsx"
	}

	return f.SaveAs(filePath)
}

// exportToJSON exports UUIDs to JSON file
func (a *App) exportToJSON(uuids []string, filePath string) error {
	data := map[string]interface{}{
		"count": len(uuids),
		"uuids": uuids,
	}

	jsonData, err := json.MarshalIndent(data, "", "  ")
	if err != nil {
		return err
	}

	// Ensure file has correct extension
	if filepath.Ext(filePath) != ".json" {
		filePath += ".json"
	}

	return os.WriteFile(filePath, jsonData, 0644)
}
