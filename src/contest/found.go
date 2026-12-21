package contest

import (
	"crypto/rand"
	"encoding/base32"
	"fmt"
	"math/big"
	"strings"
)

// Found makes the contest whole: its big screen key and judges' PIN when it has none, then the name when it has
// none. The key and PIN are logged before the setup is saved, so a named contest never lacks them, and a retry after
// a crash keeps them. A contest already whole is left as it is.
func (s *Store) Found(name string) error {
	_, err := s.RecordFrom(func(state State) []Payload {
		var missing []Payload
		if state.ScreenKey == "" {
			missing = append(missing, ScreenKeyCreated{Key: NewScreenKey()})
		}
		if state.JudgePin == "" {
			missing = append(missing, JudgePinSet{Pin: NewJudgePin()})
		}
		return missing
	})
	if err != nil {
		return err
	}
	if s.Setup().Contest.Name != "" {
		return nil
	}
	_, err = s.ChangeSetup(func(setup Setup) (Setup, error) {
		if setup.Contest.Name == "" {
			setup.Contest.Name = name
		}
		return setup, nil
	})
	return err
}

func NewScreenKey() string {
	key := make([]byte, 16)
	rand.Read(key)
	return strings.ToLower(base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(key))
}

func NewJudgePin() string {
	n, err := rand.Int(rand.Reader, big.NewInt(1_000_000))
	if err != nil {
		panic(err)
	}
	return fmt.Sprintf("%06d", n.Int64())
}
