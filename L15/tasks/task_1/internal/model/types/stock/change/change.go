package change

type Type string

const (
	Receipt    Type = "receipt"
	WriteOff   Type = "write_off"
	Correction Type = "correction"
)
