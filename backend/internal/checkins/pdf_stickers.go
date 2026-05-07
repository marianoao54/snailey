package checkins

import (
	"bytes"
	_ "embed"
	"fmt"
	"net/http"

	"github.com/jung-kurt/gofpdf"
	"github.com/marianop/snailey-walker-rewards/backend/internal/httperr"
	qrcode "github.com/skip2/go-qrcode"
)

//go:embed logo.png
var logoPNG []byte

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

		// Sticker dimensions (~90x130mm)
		stickerW = 90.0
		stickerH = 130.0

		// Margins to center the grid on the page
		marginX = (pageW - cols*stickerW) / (cols + 1)
		marginY = (pageH - rows*stickerH) / (rows + 1)

		// QR size inside sticker
		qrSize = 55.0

		// Logo size
		logoW = 18.0
		logoH = 18.0
	)

	pdf := gofpdf.New("P", "mm", "A4", "")
	pdf.SetAutoPageBreak(false, 0)

	// Create a UTF-8 translator for cp1252 (handles á, é, í, ó, ú, ñ)
	tr := pdf.UnicodeTranslatorFromDescriptor("")

	// Register the embedded logo
	logoReader := bytes.NewReader(logoPNG)
	pdf.RegisterImageOptionsReader("sw_logo", gofpdf.ImageOptions{ImageType: "PNG"}, logoReader)

	for i, table := range tables {
		slot := i % (cols * rows)
		if slot == 0 {
			pdf.AddPage()

			// Background: white page (default)
			// Draw subtle cut guide lines (thin gray dashes)
			pdf.SetDrawColor(190, 190, 190)
			pdf.SetLineWidth(0.15)
			pdf.SetDashPattern([]float64{2, 2}, 0)

			// Vertical guide lines between columns and at edges
			for c := 0; c <= cols; c++ {
				x := marginX + float64(c)*stickerW
				pdf.Line(x, marginY-3, x, pageH-marginY+3)
			}
			// Horizontal guide lines between rows and at edges
			for row := 0; row <= rows; row++ {
				y := marginY + float64(row)*stickerH
				pdf.Line(marginX-3, y, pageW-marginX+3, y)
			}
			pdf.SetDashPattern([]float64{}, 0) // Reset dash
		}

		col := slot % cols
		row := slot / cols

		x := marginX + float64(col)*stickerW
		y := marginY + float64(row)*stickerH

		// ─── Sticker content ───

		// 1. Logo centered at top
		logoX := x + (stickerW-logoW)/2
		logoY := y + 8
		pdf.ImageOptions("sw_logo", logoX, logoY, logoW, logoH, false, gofpdf.ImageOptions{ImageType: "PNG"}, 0, "")

		// 2. "SNAILEY WALKER" text under logo
		pdf.SetFont("Helvetica", "", 6)
		pdf.SetTextColor(120, 120, 120)
		pdf.SetXY(x, logoY+logoH+2)
		pdf.CellFormat(stickerW, 4, "SNAILEY WALKER", "", 0, "C", false, 0, "")

		// 3. Thin separator line
		lineY := logoY + logoH + 8
		pdf.SetDrawColor(210, 210, 210)
		pdf.SetLineWidth(0.3)
		pdf.SetDashPattern([]float64{}, 0)
		pdf.Line(x+15, lineY, x+stickerW-15, lineY)

		// 4. Generate QR code image
		qrPNG, err := qrcode.Encode(table.QrToken, qrcode.Medium, 256)
		if err != nil {
			continue
		}

		imgName := fmt.Sprintf("qr_%d", i)
		qrReader := bytes.NewReader(qrPNG)
		pdf.RegisterImageOptionsReader(imgName, gofpdf.ImageOptions{ImageType: "PNG"}, qrReader)

		// Center QR below separator
		qrX := x + (stickerW-qrSize)/2
		qrY := lineY + 4
		pdf.ImageOptions(imgName, qrX, qrY, qrSize, qrSize, false, gofpdf.ImageOptions{ImageType: "PNG"}, 0, "")

		// 5. Table name — large, bold, centered
		pdf.SetFont("Helvetica", "B", 16)
		pdf.SetTextColor(20, 20, 20)
		nameY := qrY + qrSize + 4
		pdf.SetXY(x, nameY)
		pdf.CellFormat(stickerW, 7, tr(table.Name), "", 0, "C", false, 0, "")

		// 6. Subtitle — instructional text
		pdf.SetFont("Helvetica", "", 8)
		pdf.SetTextColor(100, 100, 100)
		pdf.SetXY(x, nameY+8)
		pdf.CellFormat(stickerW, 5, tr("Escanea para sumar puntos"), "", 0, "C", false, 0, "")
	}

	w.Header().Set("Content-Type", "application/pdf")
	w.Header().Set("Content-Disposition", "attachment; filename=snailey-mesas-stickers.pdf")

	if err := pdf.Output(w); err != nil {
		httperr.RespondError(w, err, "INTERNAL_ERROR", "Failed to generate PDF", http.StatusInternalServerError)
	}
}
