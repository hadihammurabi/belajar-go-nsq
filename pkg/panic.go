package pkg

func PanicOrSkip(err error) {
	if err != nil {
		panic(err)
	}
}
