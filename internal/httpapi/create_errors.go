package httpapi

func failedCreateDecode(g *createGate) {
	g.mark("decode")
}

func failedCreateValidation(g *createGate) {
	g.mark("validation")
}
