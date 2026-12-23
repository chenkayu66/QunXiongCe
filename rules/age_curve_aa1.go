package rules

// AA1 通用年龄曲线，按相邻节点线性插值。
func ageValueAA1(raw, stat, year, born, state, special, mature int) int {
	if stat < 0 || stat >= 4 || raw < 1 || raw > 100 || year < 1 || year > 349 || born < 1 || born > year || state < 1 || state > 8 || special&0x4000 != 0 && mature == 0 {
		return raw
	}
	age := year + 1 - born
	if age > 150 {
		return raw
	}
	delta := 0
	if age <= ageKnotsAA1[0] {
		delta = ageOffsetsAA1[0][stat]
	} else if age >= ageKnotsAA1[7] {
		delta = ageOffsetsAA1[7][stat]
	} else {
		k := 0
		for age > ageKnotsAA1[k+1] {
			k++
		}
		den := ageKnotsAA1[k+1] - ageKnotsAA1[k]
		num := ageOffsetsAA1[k][stat]*den + (age-ageKnotsAA1[k])*(ageOffsetsAA1[k+1][stat]-ageOffsetsAA1[k][stat])
		if num < 0 {
			delta = -((-num + den/2) / den)
		} else {
			delta = (num + den/2) / den
		}
	}
	v := raw + delta
	if v < 1 {
		return 1
	}
	if v > 100 {
		return 100
	}
	return v
}
