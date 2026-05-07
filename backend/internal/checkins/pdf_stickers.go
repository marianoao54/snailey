package checkins

import (
	"bytes"
	"fmt"
	"net/http"

	"github.com/jung-kurt/gofpdf"
	"github.com/marianop/snailey-walker-rewards/backend/internal/httperr"
	qrcode "github.com/skip2/go-qrcode"
)

func (h *Handler) GenerateQRStickersPDF(w http.ResponseWriter, r *http.Request) {
	tables, err := h.queries.ListTables(r.Context())
	if err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to list tables", http.StatusInternalServerError)
		return
	}

	if len(tables) == 0 {
		httperr.RespondError(w, nil, "BAD_REQUEST", "No hay mesas para generar stickers", http.StatusBadRequest)
		return
	}

	// Optional zone filter
	zoneFilter := r.URL.Query().Get("zone")
	if zoneFilter != "" {
		filtered := tables[:0]
		for _, t := range tables {
			if t.Zone == zoneFilter {
				filtered = append(filtered, t)
			}
		}
		tables = filtered
	}

	// A4 dimensions in mm
	const (
		pageW = 210.0
		pageH = 297.0

		// 2 columns x 2 rows = 4 stickers per page
		cols = 2
		rows = 2

		// Sticker dimensions (~70x100mm)
		stickerW = 85.0
		stickerH = 120.0

		// Margins to center the grid
		marginX = (pageW - cols*stickerW) / (cols + 1)
		marginY = (pageH - rows*stickerH) / (rows + 1)

		// QR size inside sticker
		qrSize = 55.0
	)

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetAutoPageBreak(false, 0)

	for i, table := range tables {
		slot := i % (cols * rows)
		if slot == 0 {
			pdf.AddPage()

			// Draw cut guide lines
			pdf.SetDrawColor(200, 200, 200)
			pdf.SetLineWidth(0.2)
			for c := 0; c <= cols; c++ {
				x := marginX + float64(c)*stickerW
				if c > 0 && c < cols {
					x = marginX*float64(c) + float64(c)*stickerW
				}
				x = marginX + float64(c)*stickerW
				pdf.Line(x, 5, x, pageH-5)
			}
			for row := 0; row <= rows; row++ {
				y := marginY + float64(row)*stickerH
				pdf.Line(5, y, pageW-5, y)
			}
		}

		col := slot % cols
		row := slot / cols

		x := marginX + float64(col)*stickerW
		y := marginY + float64(row)*stickerH

		// Generate QR code image
		qrPNG, err := qrcode.Encode(table.QrToken, qrcode.Medium, 256)
		if err != nil {
			continue
		}

		// Register QR image
		imgName := fmt.Sprintf("qr_%d", i)
		reader := bytes.NewReader(qrPNG)
		pdf.RegisterImageOptionsReader(imgName, gofpdf.ImageOptions{ImageType: "PNG"}, reader)

		// Center QR in sticker
		qrX := x + (stickerW-qrSize)/2
		qrY := y + 12
		pdf.ImageOptions(imgName, qrX, qrY, qrSize, qrSize, false, gofpdf.ImageOptions{ImageType: "PNG"}, 0, "")

		// Table name - large, centered
		pdf.SetFont("Helvetica", "B", 16)
		pdf.SetTextColor(0, 0, 0)
		nameY := qrY + qrSize + 8
		pdf.SetXY(x, nameY)
		pdf.CellFormat(stickerW, 8, table.Name, "", 0, "C", false, 0, "")

		// Subtitle
		pdf.SetFont("Helvetica", "", 9)
		pdf.SetTextColor(100, 100, 100)
		pdf.SetXY(x, nameY+10)
		pdf.CellFormat(stickerW, 5, "Escane"+string(rune(0xE1))+" para sumar puntos", "", 0, "C", false, 0, "")

		// Zone label if present
		if table.Zone != "" {
			pdf.SetFont("Helvetica", "I", 8)
			pdf.SetTextColor(150, 150, 150)
			pdf.SetXY(x, y+4)
			pdf.CellFormat(stickerW, 4, table.Zone, "", 0, "C", false, 0, "")
		}
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=snailey-mesas-stickers.pdf")

	if err := pdf.Output(w); err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to generate PDF", http.StatusInternalServerError)
	}
}
