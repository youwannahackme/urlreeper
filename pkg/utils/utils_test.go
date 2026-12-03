package utils

import (
	"testing"

	"github.com/stretchr/testify/require"
)

func TestParseLinkTag(t *testing.T) {
	header := "<https://api.github.com/user/58276/repos?page=2>; rel=\"next\"," +
		"<https://api.github.com/user/58276/repos?page=10>; rel=\"last\""

	values := ParseLinkTag(header)
	require.ElementsMatch(t, []string{"https://api.github.com/user/58276/repos?page=2", "https://api.github.com/user/58276/repos?page=10"}, values, "could not parse correct links")
}

func TestParseRefreshTag(t *testing.T) {
	require.Equal(t, "/test/headers/refresh.found", ParseRefreshTag("999; url=/test/headers/refresh.found"))
	require.Equal(t, "https://example.com/next", ParseRefreshTag("0; URL=https://example.com/next"))
	require.Equal(t, "/quoted/path", ParseRefreshTag(`5; URL="/quoted/path"`))
	require.Equal(t, "/single", ParseRefreshTag(`5; Url='/single';`))
	require.Equal(t, "", ParseRefreshTag("5"))
}

func TestReplaceAllQueryParam(t *testing.T) {
	require.Equal(t, "https://example.com/search?a&b", ReplaceAllQueryParam("https://example.com/search?a=1&b=2", ""))
	require.Equal(t, "https://example.com/search?a=x&b=x", ReplaceAllQueryParam("https://example.com/search?a=1&b=2", "x"))
}

func TestExtractParentPaths(t *testing.T) {
	urls := ExtractParentPaths("https://example.com/test/path/to/file.html")
	require.ElementsMatch(t, []string{"https://example.com/test/path/to", "https://example.com/test/path", "https://example.com/test"}, urls, "could not extract correct parent paths")
}
