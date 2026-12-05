package yaml

import "gopkg.in/yaml.v3"
import "bytes"

func Format(buffer []byte) ([]byte, error) {

	var result bytes.Buffer
	var root yaml.Node

	decoder := yaml.NewDecoder(bytes.NewReader(buffer))

	if err := decoder.Decode(&root); err != nil {
		return nil, err
	}

	encoder := yaml.NewEncoder(&result)
	encoder.SetIndent(4)

	if err := encoder.Encode(&root); err != nil {
		return nil, err
	}

	if err := encoder.Close(); err != nil {
		return nil, err
	}

	return result.Bytes(), nil

}
