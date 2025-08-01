package hashid

import (
	"errors"
	"github.com/speps/go-hashids/v2"
	"golayout/internal/config"
)

type (
	HashID struct {
		hd *hashids.HashID
	}

	Advert struct {
		Uuid   int64
		Sn     uint
		CodeId uint
		Detail uint
		Source uint8
	}
)

var (
	ErrAdvertHidLenNotMatch = errors.New("参数错误")
)

func New(c *config.Config) *HashID {
	hd := hashids.NewData()
	hd.Salt = c.HashID.Salt
	hd.MinLength = c.HashID.MinLength
	if c.HashID.Alphabet != "" {
		hd.Alphabet = c.HashID.Alphabet
	}

	h, err := hashids.NewWithData(hd)
	if err != nil {
		panic(err)
	}

	return &HashID{h}
}

func (s HashID) EncodeInt64(numbers []int64) (string, error) {
	return s.hd.EncodeInt64(numbers)
}

func (s HashID) DecodeInt64(hid string) ([]int64, error) {
	return s.hd.DecodeInt64WithError(hid)
}

func (s HashID) EncodeAdvert(p *Advert) (string, error) {
	return s.hd.EncodeInt64([]int64{
		p.Uuid,
		int64(p.Sn),
		int64(p.CodeId),
		int64(p.Detail),
		int64(p.Source),
	})
}

func (s HashID) DecodeAdvert(hid string) (*Advert, error) {
	numbers, err := s.hd.DecodeInt64WithError(hid)
	if err != nil {
		return nil, err
	}
	if len(numbers) < 5 {
		return nil, ErrAdvertHidLenNotMatch
	}

	return &Advert{
		Uuid:   numbers[0],
		Sn:     uint(numbers[1]),
		CodeId: uint(numbers[2]),
		Detail: uint(numbers[3]),
		Source: uint8(numbers[4]),
	}, nil
}
