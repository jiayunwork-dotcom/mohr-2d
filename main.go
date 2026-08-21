package main

import (
	"errors"
	"fmt"
	"os"
	"strconv"
	"strings"

	"mohr-2d/internal/failure"
	"mohr-2d/internal/input"
	"mohr-2d/internal/mohr"
	"mohr-2d/internal/stress"
)

const usage = `mohr-2d: plane-stress principal stresses, Mohr circle and
Mohr-Coulomb failure assessment.

A case file supplies the in-plane stress components sigma_x, sigma_y and
tau_xy; the principal subcommand prints the principal stresses, the principal
direction theta_p and the circle radius R, then verifies the invariants.
The coulomb subcommand additionally needs cohesion c and friction angle phi
and prints whether the stress circle intersects the failure envelope.

usage:
  mohr-2d principal <case.json>
  mohr-2d coulomb <case.json> [-c <cohesion>] [-phi <degrees>]
  mohr-2d help

case.json fields:
  sigmax     normal stress on the x face (compression positive)
  sigmay     normal stress on the y face (compression positive)
  tauxy      shear stress on the x face
  cohesion   optional cohesion c, used by coulomb
  phi_deg    optional friction angle in degrees, used by coulomb

sign convention: compression positive throughout (Mohr circle and envelope
share the same sign).

errors:
  non-finite stresses, phi outside [0, 90) degrees, negative cohesion,
  missing strength fields and unreadable JSON are reported on stderr and
  exit non-zero.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
	var err error
	switch os.Args[1] {
	case "principal":
		err = runPrincipal(os.Args[2:])
	case "coulomb":
		err = runCoulomb(os.Args[2:])
	case "help", "-h", "--help":
		fmt.Print(usage)
		return
	default:
		fmt.Fprintf(os.Stderr, "mohr-2d: unknown command %q\n\n%s", os.Args[1], usage)
		os.Exit(2)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "mohr-2d: %v\n", err)
		os.Exit(1)
	}
}

func loadCase(args []string) (input.Spec, error) {
	if len(args) != 1 {
		return input.Spec{}, errors.New("exactly one case file is required")
	}
	spec, err := input.ReadFile(args[0])
	if err != nil {
		return input.Spec{}, err
	}
	if err := spec.ValidateStress(); err != nil {
		return input.Spec{}, err
	}
	return spec, nil
}

func rejectFlags(args []string) error {
	for _, a := range args {
		if strings.HasPrefix(a, "-") {
			return fmt.Errorf("principal takes no flags, got %q", a)
		}
	}
	return nil
}

func parseFlags(args []string) (c, phi *float64, rest []string, err error) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		switch {
		case a == "--c" || a == "-c":
			i++
			if i >= len(args) {
				return nil, nil, nil, errors.New("--c needs a value")
			}
			v, err := strconv.ParseFloat(args[i], 64)
			if err != nil {
				return nil, nil, nil, fmt.Errorf("--c: %w", err)
			}
			c = &v
		case strings.HasPrefix(a, "--c="):
			v, err := strconv.ParseFloat(a[len("--c="):], 64)
			if err != nil {
				return nil, nil, nil, fmt.Errorf("--c: %w", err)
			}
			c = &v
		case a == "--phi" || a == "-phi":
			i++
			if i >= len(args) {
				return nil, nil, nil, errors.New("--phi needs a value")
			}
			v, err := strconv.ParseFloat(args[i], 64)
			if err != nil {
				return nil, nil, nil, fmt.Errorf("--phi: %w", err)
			}
			phi = &v
		case strings.HasPrefix(a, "--phi="):
			v, err := strconv.ParseFloat(a[len("--phi="):], 64)
			if err != nil {
				return nil, nil, nil, fmt.Errorf("--phi: %w", err)
			}
			phi = &v
		case strings.HasPrefix(a, "-"):
			return nil, nil, nil, fmt.Errorf("unknown flag %q", a)
		default:
			rest = append(rest, a)
		}
	}
	return c, phi, rest, nil
}

func runPrincipal(args []string) error {
	if err := rejectFlags(args); err != nil {
		return err
	}
	spec, err := loadCase(args)
	if err != nil {
		return err
	}
	units := spec.Units()
	st, err := spec.StressInput()
	if err != nil {
		return err
	}
	state := st.State()
	p := state.Principal()
	if err := p.CheckClosure(state); err != nil {
		return err
	}
	if err := state.CheckPrincipalPlane(p); err != nil {
		return err
	}
	if err := state.CheckRotationToPrincipal(p); err != nil {
		return err
	}
	fmt.Print("principal stresses (compression positive)\n")
	fmt.Print(stress.FormatPrincipal(p, units))
	fmt.Printf("  invariant sigma_1+sigma_2 = %.6f = sigma_x+sigma_y\n", p.Sigma1+p.Sigma2)
	fmt.Printf("  invariant sigma_1-sigma_2 = %.6f = 2R\n", p.Sigma1-p.Sigma2)
	fmt.Printf("  max-shear plane theta     = %10.4f deg\n", state.MaxShearPlane())
	fmt.Printf("  octahedral shear          = %10.4f %s\n", state.OctahedralShear(), units)
	fmt.Printf("  mean stress               = %10.4f %s\n", state.MeanStress(), units)
	samples := state.StandardSamples(p.ThetaPDeg)
	fmt.Print("\n  circle sample planes:\n")
	fmt.Print(stress.FormatSamples(samples))
	return nil
}

func runCoulomb(args []string) error {
	cFlag, phiFlag, rest, err := parseFlags(args)
	if err != nil {
		return err
	}
	spec, err := loadCase(rest)
	if err != nil {
		return err
	}
	params, err := spec.ResolveParams(cFlag, phiFlag)
	if err != nil {
		return err
	}
	st, err := spec.StressInput()
	if err != nil {
		return err
	}
	state := st.State()
	p := state.Principal()
	if err := p.CheckClosure(state); err != nil {
		return err
	}
	if err := state.CheckPrincipalPlane(p); err != nil {
		return err
	}
	circle := mohr.FromState(state)
	if err := circle.CheckClosedForm(state); err != nil {
		return err
	}
	assessment, err := failure.Assess(circle, params)
	if err != nil {
		return err
	}
	units := spec.Units()
	fmt.Print("stress circle (compression positive)\n")
	fmt.Print(circle.Summary(units))
	fmt.Printf("  theta_p     = %10.4f deg\n", p.ThetaPDeg)
	fmt.Print("\nMohr-Coulomb assessment\n")
	fmt.Print(failure.Report(circle, params, assessment, units))
	fmt.Printf("  critical plane theta      = %10.4f deg\n", assessment.CriticalPlaneDeg(circle))
	return nil
}
