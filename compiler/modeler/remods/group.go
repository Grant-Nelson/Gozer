package remods

import "github.com/Grant-Nelson/Gozer/compiler/project"

type Group []Remodeler

var _ Remodeler = Group{}

func (group Group) Remodel(pkg *project.Package) (bool, error) {
	for _, factory := range group {
		if factory != nil {
			con, err := factory.Remodel(pkg)
			if err != nil || !con {
				return false, err
			}
		}
	}
	return true, nil
}
