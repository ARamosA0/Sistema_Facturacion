package contracts

import "errors"

// ErrPaymentWindowClosed: a digital sale was paid after its window closed and
// its seats were released. The money must be returned; the sale is not confirmed.
var ErrPaymentWindowClosed = errors.New("payment window closed")
