package main

import "math/rand/v2"

func multipleChoice(prompt string, choices ...string) quizQuestion {
	options := append([]string(nil), choices...)
	answer := options[0]
	rand.Shuffle(len(options), func(i, j int) { options[i], options[j] = options[j], options[i] })
	for i, option := range options {
		if option == answer {
			return quizQuestion{Prompt: prompt, Options: options, Correct: i}
		}
	}
	panic("missing assessment answer")
}

type bankItem struct {
	prompt  string
	choices [4]string // Correct choice first, before the presentation shuffle.
}

func bankQuestion(q quiz) quizQuestion {
	item := bankExample(q)
	return multipleChoice(item.prompt, item.choices[:]...)
}

func bankExample(q quiz) bankItem {
	stage := q.stage()
	bank := languageQuestions[q.Language][stage]
	offset := q.Answered - [3]int{0, 2, 6}[stage]
	return bank[(offset+q.TopicSet)%len(bank)]
}

var languageQuestions = map[string][3][]bankItem{
	"Python": {
		{
			{"Which expression creates a one-element tuple containing 'red'?", [4]string{"('red',)", "('red')", "['red']", "{'red'}"}},
			{"How do you retrieve 'email' from a dictionary without raising KeyError if it is absent?", [4]string{"record.get('email')", "record['email']", "record.get['email']", "record.key('email')"}},
			{"Which expression evaluates to True for an empty list items?", [4]string{"not items", "items is None", "items == ()", "bool(items)"}},
		},
		{
			{"What does a second call to collect() return here?\n\ndef collect(items=[]):\n    items.append('x')\n    return items\n\ncollect()\nprint(collect())", [4]string{"['x', 'x']", "['x']", "[]", "It raises TypeError"}},
			{"What does print(a) display after this code?\n\na = [[1], [2]]\nb = a.copy()\nb[0].append(3)", [4]string{"[[1, 3], [2]]", "[[1], [2]]", "[[1, 3], [2, 3]]", "It raises TypeError"}},
			{"What happens when list(rows) is called a second time?\n\nrows = (name.upper() for name in ['a', 'b'])\nlist(rows)", [4]string{"It returns []", "It returns ['A', 'B'] again", "It returns ['a', 'b']", "It raises StopIteration in the caller"}},
			{"What does `with open(path) as f:` do when the block ends?", [4]string{"Closes the file", "Deletes the file", "Keeps it open until Python exits", "Closes it only after a write"}},
			{"Which statement correctly re-raises the active exception from an except block?", [4]string{"raise", "return", "raise None", "assert True"}},
		},
		{
			{"What does calling funcs[0]() return after this loop?\n\nfuncs = []\nfor name in ['a', 'b', 'c']:\n    funcs.append(lambda: name)", [4]string{"'c'", "'a'", "'b'", "It raises NameError"}},
			{"What does f() return?\n\ndef f():\n    try: return 'a'\n    finally: return 'b'", [4]string{"'b'", "'a'", "None", "It raises ValueError"}},
			{"In an async function, what does calling another async function do before it is awaited or scheduled?", [4]string{"Creates a coroutine object", "Runs its body immediately to completion", "Creates a new thread", "Runs its body until the first await"}},
		},
	},
	"JavaScript": {
		{
			{"Which expression is true in JavaScript?", [4]string{"0 !== '0'", "0 === '0'", "null === undefined", "[] === []"}},
			{"Which method returns only the elements for which a predicate is true?", [4]string{"Array.prototype.filter", "Array.prototype.map", "Array.prototype.find", "Array.prototype.every"}},
			{"Which declaration allows reassigning the variable while limiting its scope to its block?", [4]string{"let", "const", "var", "import"}},
		},
		{
			{"What is a.n after this code?\n\nconst a = {n: 1};\nconst b = {...a};\nb.n = 3;", [4]string{"1", "3", "undefined", "The assignment fails because b is const"}},
			{"What does `['a', 'b'].find(x => x === 'c')` return?", [4]string{"undefined", "null", "[]", "false"}},
			{"What is result here?\n\nconst result = {count: 0}.count ?? 10;", [4]string{"0", "10", "null", "undefined"}},
			{"What value does await Promise.resolve('a').then(() => 'b') produce?", [4]string{"'b'", "'a'", "undefined", "A Promise object"}},
			{"Which array is logged?\n\nconst xs = [[1], [2]];\nconst ys = xs.slice();\nys[0].push(3);\nconsole.log(xs);", [4]string{"[[1, 3], [2]]", "[[1], [2]]", "[[1, 3], [2, 3]]", "[1, 2, 3]"}},
		},
		{
			{"In a browser, in what order do these log?\n\nsetTimeout(() => console.log('T'), 0);\nPromise.resolve().then(() => console.log('P'));\nconsole.log('S');", [4]string{"S, P, T", "S, T, P", "P, S, T", "T, P, S"}},
			{"What does `Promise.all` do if one input promise rejects?", [4]string{"It rejects", "It resolves with the other results", "It stays pending", "It retries that promise"}},
			{"What does f() resolve to?\n\nasync function f() {\n  try { return 'try'; }\n  finally { return 'finally'; }\n}", [4]string{"'finally'", "'try'", "undefined", "It rejects because finally returns"}},
		},
	},
	"TypeScript": {
		{
			{"Which declaration accepts either a string or a number?", [4]string{"let value: string | number", "let value: string & number", "let value: [string, number]", "let value: string[]"}},
			{"Which syntax declares an optional property named label?", [4]string{"label?: string", "label!: string", "label: string | never", "readonly label: string"}},
			{"Which type represents an array of booleans?", [4]string{"boolean[]", "[boolean]", "Array<boolean, boolean>", "boolean{}"}},
		},
		{
			{"Which guard allows calling toUpperCase() on value: string | number inside its true branch?", [4]string{"typeof value === 'string'", "value instanceof String", "typeof value !== 'undefined'", "value !== null"}},
			{"What type does read({id: 4}) return?\n\nfunction read<T>(value: T) { return value; }", [4]string{"{ id: number }", "T", "any", "number"}},
			{"With strictNullChecks enabled, what is user?.name typed as when user: {name: string} | undefined?", [4]string{"string | undefined", "string", "string | null", "undefined"}},
			{"Given type Shape = {kind:'circle'; radius:number} | {kind:'square'; side:number}, which check narrows shape to the circle variant?", [4]string{"shape.kind === 'circle'", "typeof shape === 'circle'", "shape instanceof Shape", "shape.kind !== undefined"}},
			{"What does a `readonly` property prevent?", [4]string{"Reassigning it through that type", "Reading it", "Passing the object into a function", "Changing every nested object"}},
		},
		{
			{"What is `keyof {id: number; name: string}`?", [4]string{"'id' | 'name'", "number | string", "string", "{id: number; name: string}"}},
			{"Which type keeps only `id` from `User`?", [4]string{"Pick<User, 'id'>", "Omit<User, 'id'>", "Partial<User>", "Required<User>"}},
			{"Which type makes every direct property of `User` optional?", [4]string{"Partial<User>", "Readonly<User>", "Required<User>", "Record<string, User>"}},
		},
	},
	"Java": {
		{
			{"Which comparison tests whether two non-null String objects contain the same characters?", [4]string{"a.equals(b)", "a == b", "a.hashCode() == b.hashCode()", "a.compareTo(b) > 0"}},
			{"Which declaration creates a variable that can hold an ArrayList of strings?", [4]string{"List<String> names = new ArrayList<>();", "List<String> names = new ArrayList<Integer>();", "List<string> names = new ArrayList<>();", "List<String> names = new List<>();"}},
			{"Which keyword declares a class that implements an interface?", [4]string{"implements", "extends", "inherits", "interface"}},
		},
		{
			{"What happens here if the method neither catches IOException nor declares it?\n\nFiles.readString(path);", [4]string{"The method fails to compile", "The method returns an empty string on failure", "The exception is silently discarded", "The code compiles because IOException is unchecked"}},
			{"What does `names.get(0)` do on an empty ArrayList?", [4]string{"Throws IndexOutOfBoundsException", "Returns null", "Returns an empty string", "Creates the first element"}},
			{"Which HashMap method checks whether a key exists, even if its value is null?", [4]string{"containsKey", "containsValue", "get", "isEmpty"}},
			{"When is a stream’s filter predicate evaluated in `names.stream().filter(predicate)`?", [4]string{"When a terminal operation consumes elements", "For every element as soon as filter returns", "When the variable holding the stream is assigned", "Only when the stream object is garbage collected"}},
			{"Which type is appropriate for an ordered collection that allows duplicates?", [4]string{"List<T>", "Set<T>", "Map<T, T>", "Optional<T>"}},
		},
		{
			{"For `Animal a = new Dog()`, which overridden `speak()` runs?", [4]string{"Dog.speak()", "Animal.speak()", "Both methods", "The call fails to compile"}},
			{"If a try-with-resources block throws, what happens to its open resource?", [4]string{"Java still calls close()", "It is left open", "Java retries the block", "Java calls close() only if the exception is caught"}},
			{"What happens when `list.add(3)` is called on `List.of(1, 2)`?", [4]string{"It throws UnsupportedOperationException", "It appends 3", "It returns false", "It replaces the last element"}},
		},
	},
	"Kotlin": {
		{
			{"Which declaration gives name a nullable String type?", [4]string{"val name: String? = null", "val name: String = null", "val name?: String = null", "val name: ?String = null"}},
			{"Which declaration allows assigning a different value to a local variable later?", [4]string{"var count = 1", "val count = 1", "const val count = 1", "fun count() = 1"}},
			{"Which expression creates a List<String> with one element?", [4]string{"listOf(\"a\")", "setOf(\"a\")", "arrayOf(\"a\")", "mapOf(\"a\" to 1)"}},
		},
		{
			{"What is result?\n\nval name: String? = null\nval result = name?.uppercase() ?: \"unknown\"", [4]string{"\"unknown\"", "null", "\"UNKNOWN\"", "It throws NullPointerException"}},
			{"A data class Box has a val items: MutableList<String>. What happens after `val b = a.copy(); b.items.add(\"x\")`?", [4]string{"a.items also contains x because copy is shallow", "Only b.items contains x because copy is deep", "Compilation fails because items is val", "Both lists remain unchanged"}},
			{"Which function removes null elements from a list?", [4]string{"filterNotNull()", "distinct()", "drop(1)", "map { it }"}},
			{"What does listOf(\"a\", \"b\").getOrNull(2) return?", [4]string{"null", "\"b\"", "\"\"", "It throws IndexOutOfBoundsException"}},
			{"Does `for (i in 1 until 4)` include 4?", [4]string{"No, it stops at 3", "Yes, both ends are included", "No, it stops at 2", "Yes, but it skips 1"}},
		},
		{
			{"If Box declares a member describe() and an extension fun Box.describe() also exists, which does Box().describe() call?", [4]string{"The member", "The extension", "An ambiguous-call compile error", "Both methods, member first"}},
			{"If describe() extensions exist for Animal and Dog : Animal, which is called by `val pet: Animal = Dog(); pet.describe()`?", [4]string{"The Animal extension because resolution uses the declared type", "The Dog extension because dispatch uses the runtime type", "Both extensions", "Neither, because extensions cannot have typed receivers"}},
			{"When does the initializer in `val value by lazy { load() }` normally run?", [4]string{"On the first read of value", "When the declaration is reached", "On every read of value", "When the declaration leaves scope"}},
		},
	},
}
