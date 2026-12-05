package perl

import "strings"

func Supports(buffer []byte) bool {

	text := strings.ToLower(string(buffer))

	return strings.Contains(text, "#!/usr/bin/perl") ||
		strings.Contains(text, "use strict") ||
		strings.Contains(text, "my $") ||
		strings.Contains(text, "sub ") ||
		strings.Contains(text, "=~")

}
