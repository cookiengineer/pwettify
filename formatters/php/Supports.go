package php

import "strings"

func Supports(buffer []byte) bool {

	text := strings.ToLower(string(buffer))

	return strings.Contains(text, "<?php") || strings.Contains(text, "<?=")

}
