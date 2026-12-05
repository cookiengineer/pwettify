package shell

func Supports(buffer []byte) bool {

	_, err := parse(buffer)

	return err == nil

}
