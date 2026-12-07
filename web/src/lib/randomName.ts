const adjectives = [
  "brave", "calm", "clever", "cosmic", "cozy", "eager", "fancy", "gentle", "happy", "jolly",
  "keen", "lively", "lucky", "mellow", "nimble", "plucky", "proud", "quick", "quiet", "rapid",
  "shiny", "silly", "sleepy", "snappy", "sunny", "swift", "tidy", "witty", "zesty", "bold",
];

const nouns = [
  "otter", "badger", "falcon", "heron", "lynx", "panda", "puffin", "raven", "walrus", "yak",
  "beaver", "bison", "cobra", "dingo", "ferret", "gecko", "hare", "ibis", "koala", "lemur",
  "marmot", "newt", "ocelot", "parrot", "quail", "robin", "stoat", "toucan", "vole", "wombat",
];

export function randomName(random: () => number = Math.random): string {
  const pick = (words: string[]) => words[Math.floor(random() * words.length)];
  return `${pick(adjectives)}-${pick(nouns)}`;
}
