package randname

var adjectives = []string{
	"brave", "calm", "clever", "cosmic", "cozy", "eager", "fancy", "gentle", "happy", "jolly",
	"keen", "lively", "lucky", "mellow", "nimble", "plucky", "proud", "quick", "quiet", "rapid",
	"shiny", "silly", "sleepy", "snappy", "sunny", "swift", "tidy", "witty", "zesty", "bold",
}

var nouns = []string{
	"otter", "badger", "falcon", "heron", "lynx", "panda", "puffin", "raven", "walrus", "yak",
	"beaver", "bison", "cobra", "dingo", "ferret", "gecko", "hare", "ibis", "koala", "lemur",
	"marmot", "newt", "ocelot", "parrot", "quail", "robin", "stoat", "toucan", "vole", "wombat",
}

// Name returns an adjective-noun pair using intn to pick each word.
func Name(intn func(int) int) string {
	return adjectives[intn(len(adjectives))] + "-" + nouns[intn(len(nouns))]
}
