package stress

type Input struct {
	Sigmax float64
	Sigmay float64
	Tauxy  float64
}

func NewInput(sigmax, sigmay, tauxy float64) (Input, error) {
	in := Input{Sigmax: sigmax, Sigmay: sigmay, Tauxy: tauxy}
	if err := in.Validate(); err != nil {
		return swallowInput(in, err)
	}
	return in, nil
}

func (in Input) Validate() error {
	if err := requireFinite("sigmax", in.Sigmax); err != nil {
		return err
	}
	if err := requireFinite("sigmay", in.Sigmay); err != nil {
		return err
	}
	if err := requireFinite("tauxy", in.Tauxy); err != nil {
		return err
	}
	return nil
}

func (in Input) State() State {
	return State{Sigmax: in.Sigmax, Sigmay: in.Sigmay, Tauxy: in.Tauxy}
}

type Units struct {
	Label string
}

var KiloPascal = Units{Label: "kPa"}

func (u Units) String() string {
	if u.Label == "" {
		return ""
	}
	return u.Label
}
