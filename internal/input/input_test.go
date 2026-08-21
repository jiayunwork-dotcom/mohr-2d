package input

import (
	"math"
	"testing"
)

func TestReadExample(t *testing.T) {
	spec, err := ReadFile("../../example/tension-shear.json")
	if err != nil {
		t.Fatal(err)
	}
	if spec.Sigmax != 120 || spec.Sigmay != -30 || spec.Tauxy != 40 {
		t.Errorf("stress fields = (%.6g, %.6g, %.6g), want (120, -30, 40)",
			spec.Sigmax, spec.Sigmay, spec.Tauxy)
	}
	if spec.Cohesion == nil || *spec.Cohesion != 80 {
		t.Errorf("cohesion=%v, want 80", spec.Cohesion)
	}
	if spec.PhiDeg == nil || *spec.PhiDeg != 20 {
		t.Errorf("phi_deg=%v, want 20", spec.PhiDeg)
	}
	if !spec.HasFailureParams() {
		t.Error("HasFailureParams should be true for the example")
	}
}

func TestDecodeErrors(t *testing.T) {
	bad := []string{
		`{`,
		`{"sigmax":1}` + ` garbage`,
		`{"sigmax":1,"sigmay":2,"tauxy":3,"cohesn":9}`,
		`[1,2,3]`,
	}
	for _, data := range bad {
		if _, err := Decode([]byte(data)); err == nil {
			t.Errorf("decode accepted %q", data)
		}
	}
}

func TestResolveParamsPrecedence(t *testing.T) {
	c80 := 80.0
	phi20 := 20.0
	phi5 := 5.0
	spec := Spec{Cohesion: &c80, PhiDeg: &phi20}
	p, err := spec.ResolveParams(nil, nil)
	if err != nil {
		t.Fatal(err)
	}
	if p.Cohesion != 80 || p.PhiDeg != 20 {
		t.Errorf("file params = (%v, %v), want (80, 20)", p.Cohesion, p.PhiDeg)
	}
	p, err = spec.ResolveParams(nil, &phi5)
	if err != nil {
		t.Fatal(err)
	}
	if p.PhiDeg != 5 {
		t.Errorf("CLI phi override = %v, want 5", p.PhiDeg)
	}
	empty := Spec{}
	if _, err := empty.ResolveParams(nil, nil); err == nil {
		t.Error("missing strength pair accepted")
	}
}

func TestResolveParamsDomain(t *testing.T) {
	cNeg := -3.0
	phiBad := 95.0
	spec := Spec{Cohesion: &cNeg, PhiDeg: &phiBad}
	if _, err := spec.ResolveParams(nil, nil); err == nil {
		t.Error("negative cohesion / phi>=90 accepted")
	}
}

func TestStressInputValidation(t *testing.T) {
	spec := Spec{Sigmax: math.NaN()}
	if _, err := spec.StressInput(); err == nil {
		t.Error("NaN sigmax accepted by StressInput")
	}
	spec = Spec{Sigmax: 1, Sigmay: 1, Tauxy: 1}
	if _, err := spec.StressInput(); err != nil {
		t.Errorf("valid stress rejected: %v", err)
	}
}

func TestExampleCatalogMatchesFile(t *testing.T) {
	for _, ex := range ExampleCatalog {
		onDisk, err := ReadFile("../../example/" + ex.Name)
		if err != nil {
			t.Errorf("%s: %v", ex.Name, err)
			continue
		}
		if onDisk.Sigmax != ex.Spec.Sigmax || onDisk.Sigmay != ex.Spec.Sigmay || onDisk.Tauxy != ex.Spec.Tauxy {
			t.Errorf("%s: stress mismatch on disk vs catalog", ex.Name)
		}
		if onDisk.Cohesion == nil || ex.Spec.Cohesion == nil || *onDisk.Cohesion != *ex.Spec.Cohesion {
			t.Errorf("%s: cohesion mismatch", ex.Name)
		}
		if onDisk.PhiDeg == nil || ex.Spec.PhiDeg == nil || *onDisk.PhiDeg != *ex.Spec.PhiDeg {
			t.Errorf("%s: phi mismatch", ex.Name)
		}
	}
}

func TestUnitsFallback(t *testing.T) {
	var spec Spec
	if spec.Units().String() != "kPa" {
		t.Errorf("default unit=%q, want kPa", spec.Units().String())
	}
	spec.Unit = "MPa"
	if spec.Units().String() != "MPa" {
		t.Errorf("unit=%q, want MPa", spec.Units().String())
	}
	if spec.NormalizeUnit() != "MPa" {
		t.Errorf("NormalizeUnit=%q, want MPa", spec.NormalizeUnit())
	}
}

func TestCheckStrengthDomains(t *testing.T) {
	bad := Spec{}
	neg := -1.0
	bad.Cohesion = &neg
	if err := bad.CheckStrengthDomains(); err == nil {
		t.Error("negative cohesion in file not rejected early")
	}
	empty := Spec{}
	if err := empty.CheckStrengthDomains(); err != nil {
		t.Errorf("file without strength pair should pass: %v", err)
	}
}
