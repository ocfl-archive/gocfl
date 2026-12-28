// Copyright 2022-2026 University Library Basel
//
// Licensed under the Apache License, Version 2.0 (the "License");
// you may not use this file except in compliance with the License.
// You may obtain a copy of the License at
//
//     http://www.apache.org/licenses/LICENSE-2.0
//
// Unless required by applicable law or agreed to in writing, software
// distributed under the License is distributed on an "AS IS" BASIS,
// WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
// See the License for the specific language governing permissions and
// limitations under the License.

package extension

import (
	"iter"
	"reflect"
	"slices"
	"strings"

	"emperror.dev/errors"
	"github.com/ocfl-archive/gocfl/gocfl-core/v4/pkg/ocfllogger"
)

type registrationStruct struct {
	builder           BuilderFunc
	externalParamFunc ExternalParamFunc
	documentation     *string
}

var registration = map[string]*registrationStruct{}

// RegisterExtensionStorageRoot registers an extension for storage roots with a given name, builder function, and external parameter function.
func RegisterExtensionStorageRoot(name string, builder BuilderFunc, externalParamFunc ExternalParamFunc, doc *string) {
	reg := &registrationStruct{
		documentation:     doc,
		builder:           builder,
		externalParamFunc: externalParamFunc,
	}
	registration["storageroot.ExtensionManager."+name] = reg
}

// RegisterExtensionObject registers an extension for objects with a given name, builder function, and external parameter function.
func RegisterExtensionObject(name string, builder BuilderFunc, externalParamFunc ExternalParamFunc, doc *string) {
	reg := &registrationStruct{
		documentation:     doc,
		builder:           builder,
		externalParamFunc: externalParamFunc,
	}
	registration["object.ExtensionManager."+name] = reg
}

// RegisterWithFactory registers all extensions with the provided factory if they have a valid builder function and match the factory's manager type.
func RegisterWithFactory[T ManagerCore[T]](fact Factory[T], logger ocfllogger.OCFLLogger) {
	typeName := reflect.TypeOf((*T)(nil)).Elem().String() + "."
	for name, reg := range registration {
		if !strings.HasPrefix(name, typeName) {
			continue
		}
		if reg == nil || reg.builder == nil {
			logger.Debug().Msgf("extension %s has no builder func", name)
			continue
		}
		fact.RegisterExtension(name[len(typeName):], reg.builder, reg.documentation)
	}
}

// GetExtensionParamValues retrieves all external parameter values for a given command.
func GetExtensionParamValues(command string, callback GetParamsFunc) error {
	extParams, err := GetExternalParams()
	if err != nil {
		return errors.Wrap(err, "GetExternalParams")
	}
	for _, param := range extParams {
		param.GetParam(command, callback)
	}
	return nil
}

// GetExternalParams returns all external parameters for all registered extensions.
func GetExternalParams() ([]*ExternalParam, error) {
	var result []*ExternalParam
	for name, reg := range registration {
		if reg == nil || reg.externalParamFunc == nil {
			continue
		}
		ps, err := reg.externalParamFunc()
		if err != nil {
			return nil, errors.Wrapf(err, "failed to get external params for extension %s", name)
		}
		for _, p := range ps {
			if p != nil {
				result = append(result, p)
			}
		}
	}
	return result, nil
}

// RegisteredExtension describes a single extension entry yielded by
// GetRegisteredExtensions, pairing its canonical extension name with the
// instantiated Extension implementation.
type RegisteredExtension struct {
	Name      string
	Extension Extension
}

// GetRegisteredExtensions returns a lazy iterator over all registered
// extensions that define a builder function, sorted by their full registry key.
//
// Each extension is instantiated only when iteration reaches it. If a builder
// fails, the iterator yields a zero RegisteredExtension together with the error
// so the caller can decide whether to abort or continue. When logger is non-nil,
// WithLogger(logger) is applied to each built extension.
//
// Note that extensions registered for both storage roots and objects are
// yielded twice (once per registration scope); callers that only need each
// unique extension once (such as DefaultConfigProvider extraction) should
// deduplicate by RegisteredExtension.Name.
func GetRegisteredExtensions(logger ocfllogger.OCFLLogger) iter.Seq2[RegisteredExtension, error] {
	return func(yield func(RegisteredExtension, error) bool) {
		names := make([]string, 0, len(registration))
		for name := range registration {
			names = append(names, name)
		}
		slices.Sort(names)

		for _, fullName := range names {
			reg := registration[fullName]
			if reg == nil || reg.builder == nil {
				continue
			}
			ext, err := reg.builder()
			if err != nil {
				if !yield(RegisteredExtension{}, errors.Wrapf(err, "failed to build extension %s", fullName)) {
					return
				}
				continue
			}
			if ext == nil {
				continue
			}
			if logger != nil {
				ext = ext.WithLogger(logger)
			}
			name := fullName
			if idx := strings.LastIndex(fullName, "."); idx >= 0 {
				name = fullName[idx+1:]
			}
			if ext.GetName() != "" {
				name = ext.GetName()
			}
			if !yield(RegisteredExtension{Name: name, Extension: ext}, nil) {
				return
			}
		}
	}
}
