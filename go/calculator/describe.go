package main

import "math"

// Sample — входные данные: выборка чисел.
type Sample struct {
	Numbers []float64 `json:"numbers"`
}

// Summary — что возвращаем: размер, среднее, дисперсия (генеральная), минимум и максимум.
type Summary struct {
	Count    int     `json:"count"`
	Mean     float64 `json:"mean"`
	Variance float64 `json:"variance"`
	Min      float64 `json:"min"`
	Max      float64 `json:"max"`
}

// describe считает характеристики за один проход (алгоритм Уэлфорда):
// не нужно хранить сумму квадратов, меньше ошибка округления на больших числах.
func describe(xs []float64) Summary {
	if len(xs) == 0 {
		return Summary{}
	}
	s := Summary{Min: math.Inf(1), Max: math.Inf(-1)}
	var m2 float64
	for _, x := range xs {
		s.Count++
		delta := x - s.Mean
		s.Mean += delta / float64(s.Count)
		m2 += delta * (x - s.Mean)
		s.Min = math.Min(s.Min, x)
		s.Max = math.Max(s.Max, x)
	}
	s.Variance = m2 / float64(s.Count)
	return s
}
