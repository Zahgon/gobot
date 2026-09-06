package keyboard

type bytes [3]byte

type KeyEvent struct {
	Bytes bytes
	Key   int
	Char  string
}

const (
	Tilde = iota + 96
	A
	B
	C
	D
	E
	F
	G
	H
	I
	J
	K
	L
	M
	N
	O
	P
	Q
	R
	S
	T
	U
	V
	W
	X
	Y
	Z
)

const (
	Escape   = 27
	Spacebar = 32
	Hyphen   = 45
	Asterisk = 42
	Plus     = 43
	Slash    = 47
	Dot      = 46
)

const (
	Zero = iota + 48
	One
	Two
	Three
	Four
	Five
	Six
	Seven
	Eight
	Nine
)

const (
	ArrowUp = iota + 65
	ArrowDown
	ArrowRight
	ArrowLeft
)

var originalState string

func Parse(input bytes) KeyEvent { _ = "STUB: not implemented"; return *new(KeyEvent) }

func configure() error { _ = "STUB: not implemented"; return nil }

func restore() error { _ = "STUB: not implemented"; return nil }

func stty(args ...string) (string, error) { _ = "STUB: not implemented"; return "", nil }
