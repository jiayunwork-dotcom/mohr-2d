package input

import "os"

func ReadFile(path string) (Spec, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return Spec{}, wrapRead(path, err)
	}
	spec, err := Decode(data)
	if err != nil {
		return Spec{}, wrapDecode(path, err)
	}
	return spec, nil
}

func ReadExample(repoRoot, name string) (Spec, error) {
	return ReadFile(repoRoot + "/example/" + name)
}
