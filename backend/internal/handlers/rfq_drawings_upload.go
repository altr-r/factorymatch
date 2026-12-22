package handlers

import (
	"crypto/rand"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"

	"gorm.io/gorm"
)

// 2.2 upload hardening: multipart limits, extension and content sniffing,
// filename/name sanitising, public-id construction. Handlers:
// rfq_drawings.go.

func readDrawingUpload(w http.ResponseWriter, r *http.Request) (drawingUploadInput, bool) {
	r.Body = http.MaxBytesReader(w, r.Body, maxDrawingMultipartBytes)
	if err := r.ParseMultipartForm(maxDrawingBytes); err != nil {
		var maxBytesError *http.MaxBytesError
		if errors.As(err, &maxBytesError) {
			writeError(w, http.StatusRequestEntityTooLarge, "drawing file is too large (max 10 MB)")
		} else {
			writeError(w, http.StatusBadRequest, "invalid multipart form")
		}
		return drawingUploadInput{}, false
	}
	if r.MultipartForm != nil {
		defer r.MultipartForm.RemoveAll()
	}

	file, header, err := r.FormFile("file")
	if err != nil {
		writeError(w, http.StatusBadRequest, "missing drawing file")
		return drawingUploadInput{}, false
	}
	defer file.Close()

	if header.Size <= 0 {
		writeError(w, http.StatusBadRequest, "drawing file is empty")
		return drawingUploadInput{}, false
	}
	if header.Size > maxDrawingBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "drawing file is too large (max 10 MB)")
		return drawingUploadInput{}, false
	}

	data, err := io.ReadAll(io.LimitReader(file, maxDrawingBytes+1))
	if err != nil {
		writeError(w, http.StatusBadRequest, "could not read drawing file")
		return drawingUploadInput{}, false
	}
	if len(data) == 0 {
		writeError(w, http.StatusBadRequest, "drawing file is empty")
		return drawingUploadInput{}, false
	}
	if len(data) > maxDrawingBytes {
		writeError(w, http.StatusRequestEntityTooLarge, "drawing file is too large (max 10 MB)")
		return drawingUploadInput{}, false
	}

	filename := sanitizeDrawingFilename(header.Filename)
	extension := strings.TrimPrefix(strings.ToLower(filepath.Ext(filename)), ".")
	contentType, allowed := drawingContentType(extension)
	if !allowed {
		writeError(
			w,
			http.StatusBadRequest,
			"drawing must be pdf, png, jpg, jpeg, dwg, dxf, step, stp or zip",
		)
		return drawingUploadInput{}, false
	}
	if !drawingContentMatchesExtension(extension, data) {
		writeError(w, http.StatusBadRequest, "drawing file content does not match its extension")
		return drawingUploadInput{}, false
	}

	name := sanitizeDrawingName(r.FormValue("name"))
	if name == "" {
		base := strings.TrimSuffix(filename, filepath.Ext(filename))
		name = sanitizeDrawingName(base)
	}
	if name == "" {
		writeError(w, http.StatusBadRequest, "drawing name is required")
		return drawingUploadInput{}, false
	}
	drawingKey := drawingSlug(name)
	if drawingKey == "" {
		writeError(w, http.StatusBadRequest, "drawing name must contain a letter or number")
		return drawingUploadInput{}, false
	}

	note := sanitizeDrawingNote(r.FormValue("note"))
	if runeCount(note) > maxDrawingNoteRunes {
		writeError(w, http.StatusBadRequest, "drawing note is too long (max 1000 characters)")
		return drawingUploadInput{}, false
	}

	return drawingUploadInput{
		Name:        name,
		DrawingKey:  drawingKey,
		Note:        note,
		Filename:    filename,
		Extension:   extension,
		ContentType: contentType,
		Data:        data,
	}, true
}

func drawingContentType(extension string) (string, bool) {
	switch extension {
	case "pdf":
		return "application/pdf", true
	case "png":
		return "image/png", true
	case "jpg", "jpeg":
		return "image/jpeg", true
	case "dwg":
		return "image/vnd.dwg", true
	case "dxf":
		return "image/vnd.dxf", true
	case "step", "stp":
		return "model/step", true
	case "zip":
		return "application/zip", true
	default:
		return "", false
	}
}

func drawingContentMatchesExtension(extension string, data []byte) bool {
	switch extension {
	case "pdf":
		return hasPrefix(data, []byte("%PDF-"))
	case "png":
		return hasPrefix(data, []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'})
	case "jpg", "jpeg":
		return hasPrefix(data, []byte{0xff, 0xd8, 0xff})
	case "zip":
		return hasPrefix(data, []byte{'P', 'K', 0x03, 0x04}) ||
			hasPrefix(data, []byte{'P', 'K', 0x05, 0x06}) ||
			hasPrefix(data, []byte{'P', 'K', 0x07, 0x08})
	default:
		// DWG, DXF and STEP variants are not reliably distinguishable with
		// the standard library's content sniffer, so extension policy is
		// the boundary for those formats in this version.
		return true
	}
}

func hasPrefix(data, prefix []byte) bool {
	if len(data) < len(prefix) {
		return false
	}
	for i := range prefix {
		if data[i] != prefix[i] {
			return false
		}
	}
	return true
}

func sanitizeDrawingFilename(filename string) string {
	filename = strings.ReplaceAll(filename, "\\", "/")
	filename = filepath.Base(filename)

	var builder strings.Builder
	for _, r := range filename {
		if unicode.IsControl(r) || r == '/' {
			continue
		}
		builder.WriteRune(r)
	}
	filename = strings.TrimSpace(builder.String())
	if filename == "." || filename == ".." {
		return ""
	}
	if runeCount(filename) <= maxDrawingFilenameRunes {
		return filename
	}
	extension := filepath.Ext(filename)
	base := strings.TrimSuffix(filename, extension)
	return truncateRunes(base, maxDrawingFilenameRunes-runeCount(extension)) + extension
}

func sanitizeDrawingName(name string) string {
	name = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) {
			return ' '
		}
		return r
	}, name)
	name = strings.Join(strings.Fields(name), " ")
	return truncateRunes(name, maxDrawingNameRunes)
}

func sanitizeDrawingNote(note string) string {
	note = strings.Map(func(r rune) rune {
		if unicode.IsControl(r) && r != '\n' && r != '\t' {
			return -1
		}
		return r
	}, note)
	return strings.TrimSpace(note)
}

func drawingSlug(name string) string {
	var builder strings.Builder
	lastWasHyphen := false
	for _, r := range strings.ToLower(name) {
		if unicode.IsLetter(r) || unicode.IsDigit(r) {
			builder.WriteRune(r)
			lastWasHyphen = false
			continue
		}
		if builder.Len() > 0 && !lastWasHyphen {
			builder.WriteByte('-')
			lastWasHyphen = true
		}
	}
	slug := strings.Trim(builder.String(), "-")
	return strings.Trim(truncateRunes(slug, maxDrawingKeyRunes), "-")
}

func truncateRunes(value string, max int) string {
	runes := []rune(value)
	if len(runes) <= max {
		return value
	}
	return string(runes[:max])
}

func runeCount(value string) int {
	return len([]rune(value))
}

func drawingPublicID(rfqID uint, drawingKey string, revision int, extension string) (string, error) {
	randomBytes := make([]byte, 8)
	if _, err := rand.Read(randomBytes); err != nil {
		return "", err
	}
	return fmt.Sprintf(
		"factorymatch/rfqs/%d/drawings/%s/rev-%d-%s.%s",
		rfqID,
		drawingKey,
		revision,
		hex.EncodeToString(randomBytes),
		extension,
	), nil
}

func isDuplicateKeyError(err error) bool {
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		return true
	}
	message := strings.ToLower(err.Error())
	return strings.Contains(message, "23505") ||
		strings.Contains(message, "duplicate key") ||
		strings.Contains(message, "unique constraint") ||
		strings.Contains(message, "idx_rfq_drawing_revision")
}

func parseDrawingPathID(
	w http.ResponseWriter,
	r *http.Request,
	param string,
	label string,
) (uint, bool) {
	id, err := strconv.ParseUint(r.PathValue(param), 10, strconv.IntSize)
	if err != nil || id == 0 {
		writeError(w, http.StatusBadRequest, "invalid "+label+" ID")
		return 0, false
	}
	return uint(id), true
}

func writeDrawingLookupError(w http.ResponseWriter, err error, notFoundMessage string) {
	if errors.Is(err, gorm.ErrRecordNotFound) {
		writeError(w, http.StatusNotFound, notFoundMessage)
		return
	}
	writeError(w, http.StatusInternalServerError, "database error")
}
