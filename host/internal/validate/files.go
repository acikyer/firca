package validate

import (
	"regexp"
	"strings"
	"unicode"

	"github.com/acikyer/firca/host/internal/protocol"
)

const (
	mimePNG = "image/png"
	// attachmentFallbackName is shown in the agent prompt when an attachment name sanitizes to nothing.
	attachmentFallbackName = "ek"
)

var attachmentMimes = map[string]bool{
	mimePNG: true, "image/jpeg": true, "image/webp": true, "image/gif": true,
	"text/plain": true, "application/pdf": true, "application/json": true,
}

var unsafeNameChars = regexp.MustCompile(`[^\w.\- ]+`)

func normalizeMime(mime string) string {
	base, _, _ := strings.Cut(mime, ";")
	return strings.Map(unicode.ToLower, strings.TrimSpace(base))
}

func cleanName(name, fallback string) string {
	clean := unsafeNameChars.ReplaceAllString(name, "")
	if r := []rune(clean); len(r) > 120 {
		clean = string(r[:120])
	}
	if clean == "" {
		return fallback
	}
	return clean
}

func checkFile(f *protocol.File, kind, fallbackName string, limit int, allowed map[string]bool) (protocol.File, error) {
	if f == nil {
		return protocol.File{}, invalid("%s is required", kind)
	}
	if len(f.Data) == 0 || len(f.Data) > limit {
		return protocol.File{}, tooLarge("%s must be 1 byte to %d MB", kind, limit>>20)
	}
	mime := normalizeMime(f.Mime)
	if !allowed[mime] {
		return protocol.File{}, invalid("%s has an unsupported type", kind)
	}
	return protocol.File{Name: cleanName(f.Name, fallbackName), Mime: mime, Data: f.Data}, nil
}

// Files holds the checked images and attachments of a request.
type Files struct {
	Screenshot  protocol.File
	Crop        protocol.File
	Attachments []protocol.File
}

// Request checks a whole create_request payload and returns it normalized.
func Request(p protocol.CreateRequestPayload) (protocol.RequestMeta, Files, error) {
	var files Files
	meta, err := Meta(p.Meta)
	if err != nil {
		return meta, files, err
	}
	pngOnly := map[string]bool{mimePNG: true}
	if files.Screenshot, err = checkFile(p.Screenshot, "screenshot", "screenshot", MaxImage, pngOnly); err != nil {
		return meta, files, err
	}
	if files.Crop, err = checkFile(p.Crop, "crop", "crop", MaxImage, pngOnly); err != nil {
		return meta, files, err
	}
	if len(p.Attachments) > MaxAttachments {
		return meta, files, tooLarge("at most %d attachments are allowed", MaxAttachments)
	}
	total := len(files.Screenshot.Data) + len(files.Crop.Data)
	for i := range p.Attachments {
		f, err := checkFile(&p.Attachments[i], "attachment", attachmentFallbackName, MaxAttachment, attachmentMimes)
		if err != nil {
			return meta, files, err
		}
		total += len(f.Data)
		files.Attachments = append(files.Attachments, f)
	}
	if total > MaxBody {
		return meta, files, tooLarge("request exceeds %d MB", MaxBody>>20)
	}
	return meta, files, nil
}
