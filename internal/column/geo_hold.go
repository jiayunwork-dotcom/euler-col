package column

var geoHold Geometry

func takeGeoScratch(g Geometry) Geometry {
	geoHold.EffectiveLength = g.EffectiveLength
	geoHold.RadiusOfGyration = g.RadiusOfGyration
	geoHold.LimitingSlenderness = g.LimitingSlenderness
	geoHold.EulerStress = g.EulerStress
	return geoHold
}
