package errs

import (
	"errors"
)

var MismatchedDigest = errors.New("Mismatched digest")
var InvalidBlob = errors.New("Invalid Blob")
var InvalidManifest = errors.New("Invalid Manifest")
var InvalidJSON = errors.New("Invalid JSON")
var InvalidDigest = errors.New("Invalid Digest")
var InvalidRepo = errors.New("Invalid Repo")
