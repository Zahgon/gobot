package spi

type spiConfig struct {
	bus   int
	chip  int
	mode  int
	bits  int
	speed int64
}

func NewConfig() Config { _ = "STUB: not implemented"; return *new(Config) }

func WithBusNumber(busNum int) func(Config) { _ = "STUB: not implemented"; return nil }

func WithChipNumber(chipNum int) func(Config) { _ = "STUB: not implemented"; return nil }

func WithMode(mode int) func(Config) { _ = "STUB: not implemented"; return nil }

func WithBitCount(bitCount int) func(Config) { _ = "STUB: not implemented"; return nil }

func WithSpeed(speed int64) func(Config) { _ = "STUB: not implemented"; return nil }

func (s *spiConfig) SetBusNumber(bus int) { _ = "STUB: not implemented"; return }

func (s *spiConfig) GetBusNumberOrDefault(d int) int { _ = "STUB: not implemented"; return 0 }

func (s *spiConfig) SetChipNumber(chip int) { _ = "STUB: not implemented"; return }

func (s *spiConfig) GetChipNumberOrDefault(d int) int { _ = "STUB: not implemented"; return 0 }

func (s *spiConfig) SetMode(mode int) { _ = "STUB: not implemented"; return }

func (s *spiConfig) GetModeOrDefault(d int) int { _ = "STUB: not implemented"; return 0 }

func (s *spiConfig) SetBitCount(bits int) { _ = "STUB: not implemented"; return }

func (s *spiConfig) GetBitCountOrDefault(d int) int { _ = "STUB: not implemented"; return 0 }

func (s *spiConfig) SetSpeed(speed int64) { _ = "STUB: not implemented"; return }

func (s *spiConfig) GetSpeedOrDefault(d int64) int64 { _ = "STUB: not implemented"; return 0 }
