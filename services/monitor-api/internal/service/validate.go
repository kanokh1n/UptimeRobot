package service

import "net/url"

func validate(interval int, u string) error {
	parsedURL, err := url.ParseRequestURI(u)
	if err != nil {
		return ErrInvalidURL
	}

	if parsedURL.Scheme != "http" && parsedURL.Scheme != "https" {
		return ErrInvalidURL
	}

	if interval <= 0 {
		return ErrInvalidInterval
	}

	return nil
}
