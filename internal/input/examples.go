package input

type KnownExample struct {
	Name string
	Spec Spec
}

var ExampleCatalog = []KnownExample{
	{
		Name: "tension-shear.json",
		Spec: Spec{
			Sigmax:   120.0,
			Sigmay:   -30.0,
			Tauxy:    40.0,
			Cohesion: floatPtr(80.0),
			PhiDeg:   floatPtr(20.0),
		},
	},
}

func LookupExample(name string) (Spec, bool) {
	for _, e := range ExampleCatalog {
		if e.Name == name {
			return e.Spec, true
		}
	}
	return Spec{}, false
}

func floatPtr(v float64) *float64 {
	return &v
}
