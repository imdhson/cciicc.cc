//go:build windows

package storage

import "os"

// HardenUploadedFile attaches the NTFS Mark-of-the-Web (ZoneId=3, Internet) Alternate Data Stream
// so Windows Defender / SmartScreen treats uploaded payloads as untrusted Internet-origin files.
// On non-NTFS volumes where ADS is unsupported, errors are ignored gracefully.
func HardenUploadedFile(path string) error {
	const motw = "[ZoneTransfer]\r\nZoneId=3\r\n"
	_ = os.WriteFile(path+":Zone.Identifier", []byte(motw), 0600)
	return nil
}
