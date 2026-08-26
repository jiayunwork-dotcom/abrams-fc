package input

import "fmt"

func LoadMany(paths ...string) ([]Spec, []error) {
	specs := make([]Spec, 0, len(paths))
	errs := make([]error, 0, len(paths))
	for _, p := range paths {
		s, err := LoadFile(p)
		if err != nil {
			errs = append(errs, err)
			continue
		}
		specs = append(specs, s)
	}
	return specs, errs
}

func DescribeMany(paths ...string) string {
	specs, errs := LoadMany(paths...)
	ok := 0
	fail := 0
	var out string
	for _, s := range specs {
		out += Describe(s)
		out += "\n"
		ok++
	}
	for _, e := range errs {
		out += fmt.Sprintf("<failed: %v>\n\n", e)
		fail++
	}
	out += fmt.Sprintf("%d loaded, %d failed\n", ok, fail)
	return out
}
