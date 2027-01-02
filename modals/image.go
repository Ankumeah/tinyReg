package modals

import (
	"log"
	"regexp"
	"strings"
)

var imageRegex *regexp.Regexp
var imageRefRegex *regexp.Regexp

func init() {
	// Good luck reading this
	re, err := regexp.CompilePOSIX(`^[a-z0-9]+(([._]|__|-+)[a-z0-9]+)*$`)
	if err != nil {
		log.Fatalf("Error compiling imageRegex: %v\n", err)
	}

	// This one is not so bad
	rre, err := regexp.CompilePOSIX(`^[a-zA-Z0-9_][a-zA-Z0-9._-]{0,127}$`)
	if err != nil {
		log.Fatalf("Error compiling imageRefRegex: %v\n", err)
	}

	imageRegex = re
	imageRefRegex = rre
}

type Image struct {
	Owner string
	Name  string
	Ref   string

	Tagged bool
}

func NewImage(owner string, name string, ref string) (Image, bool) {
	image := Image{}

	if !imageRegex.MatchString(owner) || !imageRegex.MatchString(name) {
		return image, false
	}

	if ref != "" {
		hash, ok := strings.CutPrefix(ref, "sha256:")
		if ok {
			ref = hash
		} else {
			if !imageRegex.MatchString(ref) {
				return image, false
			}
			image.Tagged = true
		}
	}

	image.Owner = owner
	image.Name = name
	image.Ref = ref

	return image, true
}

func (i Image) String() string {
	return i.Owner + "/" + i.Name
}
