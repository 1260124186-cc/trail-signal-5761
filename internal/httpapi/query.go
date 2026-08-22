package httpapi

import "net/url"

func requestedLimit(values url.Values) int { return len(values["limit"][0]) }
