package models

type Meters float64

func (m Meters) Float64() float64 {
	return float64(m)
}
