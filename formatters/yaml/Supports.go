package yaml

import "gopkg.in/yaml.v3"

func Supports(buffer []byte) bool {

	var data interface{}

	if err := yaml.Unmarshal(buffer, &data); err != nil {
		return false
	}

	switch data.(type) {
	case map[string]interface{}, map[interface{}]interface{}, []interface{}:
		return true
	default:
		return false
	}

}
