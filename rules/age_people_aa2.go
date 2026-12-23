package rules

// These fields follow the original age getter and age-label mode branches.
func ageWorldActiveAA2(mode, submode uint32) bool {
	return mode <= 3 && mode != 2 && (mode != 3 || submode != 0)
}

func agePersonValueAA2(raw, stat, year, born, state, special, mature, id int, mode, submode uint32) int {
	if !ageWorldActiveAA2(mode, submode) || special&0x400 != 0 {
		return raw
	}
	if stat < 0 || stat >= 4 {
		return raw
	}
	curves, ok := agePeopleAA2[id]
	points := curves[stat]
	if !ok || len(points) == 0 {
		return ageValueAA1(raw, stat, year, born, state, special, mature)
	}
	if raw < 1 || raw > 100 || year < 1 || year > 349 || born < 1 || born > year || state < 1 || state > 8 || special&0x4000 != 0 && mature == 0 {
		return raw
	}
	age := year + 1 - born
	if age > 150 {
		return raw
	}
	delta := 0
	if age <= points[0].age {
		delta = points[0].delta
	} else if age >= points[len(points)-1].age {
		delta = points[len(points)-1].delta
	} else {
		k := 0
		for age > points[k+1].age {
			k++
		}
		den := points[k+1].age - points[k].age
		num := points[k].delta*den + (age-points[k].age)*(points[k+1].delta-points[k].delta)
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
