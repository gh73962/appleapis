package appstoreserver

import _ "embed"

//go:embed certs/AppleIncRootCertificate.cer
var appleRootCA []byte

//go:embed certs/AppleRootCA-G2.cer
var appleRootCAG2 []byte

//go:embed certs/AppleRootCA-G3.cer
var appleRootCAG3 []byte

func defaultRootCertificates() [][]byte {
	return [][]byte{
		append([]byte(nil), appleRootCA...),
		append([]byte(nil), appleRootCAG2...),
		append([]byte(nil), appleRootCAG3...),
	}
}
