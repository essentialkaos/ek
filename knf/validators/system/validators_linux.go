// Package system provides KNF validators for checking system items (user, groups,
// network interfaces)
package system

// ////////////////////////////////////////////////////////////////////////////////// //
//                                                                                    //
//                         Copyright (c) 2026 ESSENTIAL KAOS                          //
//      Apache License, Version 2.0 <https://www.apache.org/licenses/LICENSE-2.0>     //
//                                                                                    //
// ////////////////////////////////////////////////////////////////////////////////// //

import (
	"fmt"

	"github.com/essentialkaos/ek/v14/knf"
	"github.com/essentialkaos/ek/v14/system"
)

// ////////////////////////////////////////////////////////////////////////////////// //

var (
	// Interface returns error if configuration property contains name of network
	// interface which is not present on the system
	Interface = validateInterface
)

// ////////////////////////////////////////////////////////////////////////////////// //

func validateInterface(config knf.IConfig, prop string, value any) error {
	v := config.GetS(prop)

	if v == "" {
		return nil
	}

	stats, err := system.GetInterfacesStats()

	if err != nil {
		return fmt.Errorf("can't get interfaces info: %v", err)
	}

	_, isPresent := stats[v]

	if !isPresent {
		return fmt.Errorf("interface %q is not present on the system", v)
	}

	return nil
}
