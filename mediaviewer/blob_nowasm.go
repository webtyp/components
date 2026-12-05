//go:build !wasm

package mediaviewer

const pdfMagic = "%PDF-"

func createPDFBlobURL(data []byte) string {
	if len(data) < len(pdfMagic) || string(data[:len(pdfMagic)]) != pdfMagic {
		return ""
	}
	return "blob:pdf"
}

func revokeBlobURL(string) {}

func supportsInlinePDF() bool { return true }
