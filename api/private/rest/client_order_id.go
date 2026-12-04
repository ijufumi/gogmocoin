package rest

import (
	"fmt"
	"regexp"
)

// maxClientOrderIDLength is the maximum length of a clientOrderId accepted by GMO Coin.
const maxClientOrderIDLength = 36

var clientOrderIDPattern = regexp.MustCompile(`^[0-9A-Za-z]+$`)

// validateClientOrderID checks that id is 1 to 36 alphanumeric characters, as GMO Coin
// requires. It catches malformed values (e.g. a UUID with hyphens) before they are sent.
func validateClientOrderID(id string) error {
	if len(id) == 0 || len(id) > maxClientOrderIDLength || !clientOrderIDPattern.MatchString(id) {
		return fmt.Errorf("clientOrderId must be 1 to %d alphanumeric characters: %q", maxClientOrderIDLength, id)
	}
	return nil
}
