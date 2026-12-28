package main

import (
	"fmt"
	"slices"
	"strings"
)

const (
	mimeValid = iota
	mimeDiscouraged
	mimeInvalid
)

var mimeAliases = map[string]string{
	"zz-application/zz-winassoc-123": "application/vnd.lotus-1-2-3",
	"zz-application/zz-winassoc-cab": "application/vnd.ms-cab-compressed",
	"zz-application/zz-winassoc-cdr": "application/vnd.corel-draw",
	"zz-application/zz-winassoc-doc": "application/vnd.ms-word",
	"zz-application/zz-winassoc-hlp": "application/winhlp",
	"zz-application/zz-winassoc-ini": "text/plain",
	"zz-application/zz-winassoc-lwp": "application/vnd.lotus-wordpro",
	"zz-application/zz-winassoc-lzh": "application/x-lzh-compressed",
	"zz-application/zz-winassoc-mdb": "application/vnd.ms-access",
	"zz-application/zz-winassoc-uu":  "text/x-uuencode",
	"zz-application/zz-winassoc-xls": "application/vnd.ms-excel",
	"flv-application/octet-stream":   "video/x-flv",
}

func validMimeChars(token string) bool {
	for i := 0; i < len(token); i++ {
		if c := token[i]; c <= 32 || c == 127 || strings.IndexByte("()<>@,;:\\\"/[]?=", c) >= 0 {
			return false
		}
	}
	return true
}

// mimeTypeProblem says whether a MIME type is fine, and if not, why
func mimeTypeProblem(mimeType string) (int, string) {
	media, subtype, found := strings.Cut(mimeType, "/")
	switch {
	case !found:
		return mimeInvalid, fmt.Sprintf("\"%s\" does not contain a subtype", mimeType)
	case subtype == "":
		return mimeInvalid, fmt.Sprintf("\"%s\" contains an empty subtype", mimeType)
	case !validMimeChars(subtype):
		return mimeInvalid, fmt.Sprintf("\"%s\" contains an invalid character in the subtype", mimeType)
	}

	result, reason := mediaTypeProblem(media)
	if result == mimeValid ||
		slices.Contains([]string{"message/rfc822", "multipart/related", "misc/ultravox"}, mimeType) {
		return mimeValid, ""
	}
	if replacement, ok := mimeAliases[mimeType]; ok && result == mimeInvalid {
		return mimeDiscouraged, fmt.Sprintf("\"%s\" should be replaced with \"%s\"", mimeType, replacement)
	}
	return result, reason
}

func mediaTypeProblem(media string) (int, string) {
	switch media {
	case "inode", "x-content", "x-scheme-handler", "chemical",
		"application", "audio", "font", "image", "model", "text", "video":
		return mimeValid, ""
	case "x-directory":
		return mimeDiscouraged, fmt.Sprintf("\"%s\" is an old media type that should be replaced with "+
			"a modern equivalent", media)
	}
	if strings.HasPrefix(media, "x-") || strings.HasPrefix(media, "X-") {
		if !validMimeChars(media[2:]) {
			return mimeInvalid, fmt.Sprintf("\"%s\" a media type that contains an invalid character", media)
		}
		return mimeDiscouraged, fmt.Sprintf("the use of \"%s\" as media type is strongly discouraged in favor "+
			"of a subtype of the \"application\" media type", media)
	}
	switch media {
	case "message", "multipart":
		return mimeDiscouraged, fmt.Sprintf("\"%s\" is a media type that probably does not make sense in "+
			"this context", media)
	case "example":
		return mimeInvalid, fmt.Sprintf("\"%s\" is a media type that must not be used", media)
	}
	return mimeInvalid, fmt.Sprintf("\"%s\" is an unregistered media type", media)
}
