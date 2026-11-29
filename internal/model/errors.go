package model

import "errors"

// ErrLocationNotFound indica que o geocoding não encontrou o destino informado.
var ErrLocationNotFound = errors.New("location not found")
