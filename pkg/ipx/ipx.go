package ipx

import (
	"errors"
	"math"
	"net"
)

type Ipx struct {
}

var (
	ErrInvalidIpv4Format = errors.New("invalid ipv4 format")
	ErrBeyondScopeIpv4   = errors.New("beyond the scope of ipv4")
)

func New() *Ipx {
	return &Ipx{}
}

// MustConvertIPString2Long 把ip字符串转为数值
func (s *Ipx) MustConvertIPString2Long(ip string) uint {
	i, err := s.IP2Long(net.ParseIP(ip))
	if err != nil {
		panic(err)
	}

	return i
}

// IPString2Long 把ip字符串转为数值
func (s *Ipx) IPString2Long(ip string) (uint, error) {
	return s.IP2Long(net.ParseIP(ip))
}

// IP2Long 把net.IP转为数值
func (Ipx) IP2Long(ip net.IP) (uint, error) {
	b := ip.To4()
	if b == nil {
		return 0, ErrInvalidIpv4Format
	}

	return uint(b[3]) | uint(b[2])<<8 | uint(b[1])<<16 | uint(b[0])<<24, nil
}

// Long2IPString 把数值转为ip字符串
func (s *Ipx) Long2IPString(i uint) (string, error) {
	ip, err := s.Long2IP(i)
	if err != nil {
		return "", err
	}

	return ip.String(), nil
}

// Long2IP 把数值转为net.IP
func (Ipx) Long2IP(i uint) (net.IP, error) {
	if i > math.MaxUint32 {
		return nil, ErrBeyondScopeIpv4
	}

	ip := make(net.IP, net.IPv4len)
	ip[0] = byte(i >> 24)
	ip[1] = byte(i >> 16)
	ip[2] = byte(i >> 8)
	ip[3] = byte(i)

	return ip, nil
}
