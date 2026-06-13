package cli

import (
	"errors"

	"github.com/tamnd/leanpub-cli/leanpub"
)

func isNotFound(err error) bool {
	return errors.Is(err, leanpub.ErrNotFound)
}
