package steam

import (
	"bytes"
	"encoding/csv"
	"encoding/json"
	"fmt"
	"strconv"
	"strings"

	"SteamTools/internal/models"
)

func LibraryCompareToJSON(result models.LibraryCompareResult) (string, error) {
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("JSON 序列化失败: %w", err)
	}
	return string(data), nil
}

func LibraryCompareToCSV(result models.LibraryCompareResult) (string, error) {
	if len(result.ValidIDs) == 0 {
		return "", fmt.Errorf("无比对数据可导出")
	}
	var buf bytes.Buffer
	w := csv.NewWriter(&buf)

	header := []string{"section", "appId", "name"}
	caps := captionsFromCompareAccounts(result.Accounts)
	for _, id := range result.ValidIDs {
		p := captionOf(caps, id)
		header = append(header, p+"_playtime_min", p+"_last_played", p+"_price")
	}
	header = append(header, "highlight", "highlightReason")
	if err := w.Write(header); err != nil {
		return "", err
	}

	writeRows := func(section string, rows []models.CompareGameRow) error {
		for _, row := range rows {
			rec := []string{section, strconv.Itoa(row.AppID), row.Name}
			cellMap := make(map[string]models.CompareAccountCell, len(row.Cells))
			for _, c := range row.Cells {
				cellMap[c.SteamID] = c
			}
			for _, id := range result.ValidIDs {
				c := cellMap[id]
				price := csvPrice(c.PriceFailed, c.Price)
				if c.HasGame {
					rec = append(rec, strconv.Itoa(c.PlaytimeForever), c.LastPlayed, price)
				} else {
					rec = append(rec, "-", "-", price)
				}
			}
			hl := "否"
			if row.Highlight {
				hl = "是"
			}
			rec = append(rec, hl, row.HighlightReason)
			if err := w.Write(rec); err != nil {
				return err
			}
		}
		return nil
	}

	if err := writeRows("intersection", result.Intersection); err != nil {
		return "", err
	}
	for _, block := range result.Exclusive {
		sec := "exclusive_" + captionOf(caps, block.SteamID)
		if err := writeRows(sec, block.Games); err != nil {
			return "", err
		}
	}
	if err := writeRows("union", result.Union); err != nil {
		return "", err
	}

	w.Flush()
	if err := w.Error(); err != nil {
		return "", err
	}
	return buf.String(), nil
}

func LibraryCompareSummary(result models.LibraryCompareResult) string {
	var b strings.Builder
	b.WriteString(fmt.Sprintf("共同（≥2）%d · 并集 %d", len(result.Intersection), len(result.Union)))
	for _, block := range result.Exclusive {
		b.WriteString(fmt.Sprintf(" · %s 独有 %d", formatExportCaption(block.Label, block.SteamID), len(block.Games)))
	}
	return b.String()
}
