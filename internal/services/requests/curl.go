package requests

import (
	"context"

	"wayfare/internal/core/engine"
	"wayfare/internal/formats/curl"
	"wayfare/internal/store/storage"
)

// ParseCurl reads a pasted curl command.
func (s *RequestService) ParseCurl(command string) (curl.Command, error) {
	return curl.Parse(command)
}

// FormatCurl writes a request as a curl command, with an environment's
// variables filled in.
func (s *RequestService) FormatCurl(ctx context.Context, environmentID string, saved storage.Request, options SendOptions) (string, error) {
	values, err := s.values(environmentID)
	if err != nil {
		return "", err
	}
	request := engine.Fill(Outgoing(saved, options), values)
	// curl cannot get a token by itself, so the command carries one.
	if request.OAuth2 != nil {
		if request.Token, err = s.client.Sender.Token(ctx, request); err != nil {
			return "", err
		}
	}
	return curl.Format(request)
}
