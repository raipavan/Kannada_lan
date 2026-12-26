package docs

import "github.com/namma-kannada/namma/internal/textutil"

type Kind string

const (
	KindKeyword Kind = "keyword"
	KindLiteral Kind = "literal"
	KindBuiltin Kind = "builtin"
)

type Spelling struct {
	Kanglish string
	Kannada  string
}

type Entry struct {
	Kind      Kind
	Spellings []Spelling // [0] is canonical; others are 1:1 aliases for lossless conversion
	Signature string
	Params    []string // parameter labels for signatureHelp
	DescEn    string
	DescKn    string
	Example   string
}

var Catalog = []Entry{
	// --- Keywords ---
	{
		Kind:      KindKeyword,
		Spellings: []Spelling{{Kanglish: "idu", Kannada: "ಇದು"}},
		Signature: "idu <hesaru> = <bele>",
		DescEn:    "Declares a variable in the current scope (optional — direct assignment also works).",
		DescKn:    "ಹೊಸ ವೇರಿಯಬಲ್ ಅನ್ನು ವ್ಯಾಖ್ಯಾನಿಸುತ್ತದೆ (ಐಚ್ಛಿಕ — ನೇರವಾಗಿಯೂ ಮೌಲ್ಯ ನೀಡಬಹುದು).",
		Example:   "ಇದು ಹೆಸರು = \"ಕರ್ನಾಟಕ\"",
	},
	{
		Kind: KindKeyword,
		Spellings: []Spelling{
			{Kanglish: "ondvele", Kannada: "ಒಂದುವೇಳೆ"},
			{Kanglish: "aadre", Kannada: "ಆದರೆ"},
		},
		Signature: "ondvele <condition>:",
		DescEn:    "Starts a conditional (if) block that runs when the condition is truthy.",
		DescKn:    "ಷರತ್ತು ಸರಿ (true) ಇದ್ದಾಗ ಮಾತ್ರ ಕೋಡ್ ಬ್ಲಾಕ್ ಅನ್ನು ಚಾಲನೆ ಮಾಡುತ್ತದೆ (if).",
		Example:   "ಒಂದುವೇಳೆ ವಯಸ್ಸು >= 18:\n    ಹೇಳು(\"ವಯಸ್ಕ\")",
	},
	{
		Kind:      KindKeyword,
		Spellings: []Spelling{{Kanglish: "athava_ondvele", Kannada: "ಅಥವಾ_ಒಂದುವೇಳೆ"}},
		Signature: "athava_ondvele <condition>:",
		DescEn:    "Adds an else-if (elif) branch after 'ondvele'.",
		DescKn:    "'ಒಂದುವೇಳೆ' ನಂತರ ಇನ್ನೊಂದು ಷರತ್ತನ್ನು ಪರೀಕ್ಷಿಸುತ್ತದೆ (elif).",
		Example:   "ಅಥವಾ_ಒಂದುವೇಳೆ ಅಂಕ >= 60:\n    ಹೇಳು(\"ಪಾಸ್\")",
	},
	{
		Kind: KindKeyword,
		Spellings: []Spelling{
			{Kanglish: "illandre", Kannada: "ಇಲ್ಲಂದ್ರೆ"},
			{Kanglish: "illadidre", Kannada: "ಇಲ್ಲದಿದ್ದರೆ"},
		},
		Signature: "illandre:",
		DescEn:    "Fallback branch (else) when previous conditions are false.",
		DescKn:    "ಹಿಂದಿನ ಎಲ್ಲಾ ಷರತ್ತುಗಳು ತಪ್ಪು ಇದ್ದಾಗ ಚಾಲನೆಯಾಗುವ ಬ್ಲಾಕ್ (else).",
		Example:   "ಇಲ್ಲದಿದ್ದರೆ:\n    ಹೇಳು(\"ಮತ್ತೆ ಪ್ರಯತ್ನಿಸಿ\")",
	},
	{
		Kind:      KindKeyword,
		Spellings: []Spelling{{Kanglish: "iruvavaregu", Kannada: "ಇರುವವರೆಗೆ"}},
		Signature: "iruvavaregu <condition>:",
		DescEn:    "Repeats a block while the condition stays truthy (while loop).",
		DescKn:    "ಷರತ್ತು ಸರಿ ಇರುವವರೆಗೆ ಕೋಡ್ ಬ್ಲಾಕ್ ಅನ್ನು ಮತ್ತೆ ಮತ್ತೆ ಚಾಲನೆ ಮಾಡುತ್ತದೆ (while).",
		Example:   "ಇರುವವರೆಗೆ i < 5:\n    ಹೇಳು(i)\n    i += 1",
	},
	{
		Kind:      KindKeyword,
		Spellings: []Spelling{{Kanglish: "prati", Kannada: "ಪ್ರತಿ"}},
		Signature: "prati <item> olage <iterable>:",
		DescEn:    "Iterates over each item in a list, string (by Kannada akshara), or dictionary (for loop).",
		DescKn:    "ಪಟ್ಟಿ, ಪದ ಅಥವಾ ಶಬ್ದಕೋಶದ ಪ್ರತಿಯೊಂದು ಅಂಶದ ಮೇಲೆ ಲೂಪ್ ಮಾಡುತ್ತದೆ (for).",
		Example:   "ಪ್ರತಿ i ಒಳಗೆ ಶ್ರೇಣಿ(1, 6):\n    ಹೇಳು(i)",
	},
	{
		Kind:      KindKeyword,
		Spellings: []Spelling{{Kanglish: "olage", Kannada: "ಒಳಗೆ"}},
		Signature: "prati <item> olage <iterable>:",
		DescEn:    "Pairs with 'prati' to specify the collection to iterate over ('in').",
		DescKn:    "'ಪ್ರತಿ' ಲೂಪ್‌ನಲ್ಲಿ ಯಾವ ಪಟ್ಟಿ/ಪದದ ಒಳಗೆ ಲೂಪ್ ಮಾಡಬೇಕು ಎಂಬುದನ್ನು ಸೂಚಿಸುತ್ತದೆ.",
		Example:   "ಪ್ರತಿ ಹಣ್ಣು ಒಳಗೆ ಹಣ್ಣುಗಳು:\n    ಹೇಳು(ಹಣ್ಣು)",
	},
	{
		Kind: KindKeyword,
		Spellings: []Spelling{
			{Kanglish: "kelsa", Kannada: "ಕೆಲಸ"},
			{Kanglish: "karya", Kannada: "ಕಾರ್ಯ"},
		},
		Signature: "kelsa <name>(params...):",
		DescEn:    "Defines a reusable function (supports recursion and lexical closures).",
		DescKn:    "ಪುನಃ ಬಳಸಬಹುದಾದ ಕಾರ್ಯವನ್ನು (function) ವ್ಯಾಖ್ಯಾನಿಸುತ್ತದೆ.",
		Example:   "ಕಾರ್ಯ ಕೂಡಿಸು(a, b):\n    ವಾಪಸ್ a + b",
	},
	{
		Kind:      KindKeyword,
		Spellings: []Spelling{{Kanglish: "vapas", Kannada: "ವಾಪಸ್"}},
		Signature: "vapas [value]",
		DescEn:    "Exits the current function and optionally returns a value.",
		DescKn:    "ಕಾರ್ಯದಿಂದ ಹೊರಬಂದು ಫಲಿತಾಂಶವನ್ನು ಹಿಂತಿರುಗಿಸುತ್ತದೆ (return).",
		Example:   "ವಾಪಸ್ a + b",
	},
	{
		Kind:      KindKeyword,
		Spellings: []Spelling{{Kanglish: "nillisu", Kannada: "ನಿಲ್ಲಿಸು"}},
		Signature: "nillisu",
		DescEn:    "Immediately exits the innermost 'iruvavaregu' or 'prati' loop (break).",
		DescKn:    "ಪ್ರಸ್ತುತ ಲೂಪ್ ಅನ್ನು ತಕ್ಷಣ ನಿಲ್ಲಿಸಿ ಹೊರಬರುತ್ತದೆ (break).",
		Example:   "ಒಂದುವೇಳೆ x == 0:\n    ನಿಲ್ಲಿಸು",
	},
	{
		Kind:      KindKeyword,
		Spellings: []Spelling{{Kanglish: "munduvari", Kannada: "ಮುಂದುವರಿ"}},
		Signature: "munduvari",
		DescEn:    "Skips the rest of the current loop body and jumps to the next iteration (continue).",
		DescKn:    "ಈ ಸುತ್ತಿನ ಉಳಿದ ಭಾಗವನ್ನು ಬಿಟ್ಟು ಮುಂದಿನ ಸುತ್ತಿಗೆ ಹೋಗುತ್ತದೆ (continue).",
		Example:   "ಒಂದುವೇಳೆ i % 2 == 0:\n    ಮುಂದುವರಿ",
	},
	{
		Kind:      KindKeyword,
		Spellings: []Spelling{{Kanglish: "mattu", Kannada: "ಮತ್ತು"}},
		Signature: "<left> mattu <right>",
		DescEn:    "Short-circuit logical AND operator.",
		DescKn:    "ಎರಡೂ ಷರತ್ತುಗಳು ಸರಿ ಇದ್ದಾಗ ಮಾತ್ರ ಸರಿ ನೀಡುವ ತಾರ್ಕಿಕ ಚಿಹ್ನೆ (and).",
		Example:   "ಒಂದುವೇಳೆ a > 0 ಮತ್ತು b > 0:",
	},
	{
		Kind:      KindKeyword,
		Spellings: []Spelling{{Kanglish: "athava", Kannada: "ಅಥವಾ"}},
		Signature: "<left> athava <right>",
		DescEn:    "Short-circuit logical OR operator.",
		DescKn:    "ಯಾವುದಾದರೂ ಒಂದು ಷರತ್ತು ಸರಿ ಇದ್ದರೆ ಸರಿ ನೀಡುವ ತಾರ್ಕಿಕ ಚಿಹ್ನೆ (or).",
		Example:   "ಒಂದುವೇಳೆ ದಿನ == \"ಶನಿವಾರ\" ಅಥವಾ ದಿನ == \"ಭಾನುವಾರ\":",
	},
	{
		Kind:      KindKeyword,
		Spellings: []Spelling{{Kanglish: "alla", Kannada: "ಅಲ್ಲ"}},
		Signature: "alla <expr>",
		DescEn:    "Logical NOT operator; inverts truthiness.",
		DescKn:    "ತಾರ್ಕಿಕ ಮೌಲ್ಯವನ್ನು ವಿರುದ್ಧವಾಗಿಸುತ್ತದೆ (not).",
		Example:   "ಒಂದುವೇಳೆ ಅಲ್ಲ ಮುಗಿದಿದೆ:",
	},

	// --- Literals ---
	{
		Kind: KindLiteral,
		Spellings: []Spelling{
			{Kanglish: "sari", Kannada: "ಸರಿ"},
			{Kanglish: "nija", Kannada: "ನಿಜ"},
		},
		Signature: "sari",
		DescEn:    "Boolean true literal.",
		DescKn:    "ತಾರ್ಕಿಕ ಸರಿ (true) ಮೌಲ್ಯ.",
		Example:   "ಇದು ಸಕ್ರಿಯ = ಸರಿ",
	},
	{
		Kind: KindLiteral,
		Spellings: []Spelling{
			{Kanglish: "tappu", Kannada: "ತಪ್ಪು"},
			{Kanglish: "sullu", Kannada: "ಸುಳ್ಳು"},
		},
		Signature: "tappu",
		DescEn:    "Boolean false literal.",
		DescKn:    "ತಾರ್ಕಿಕ ತಪ್ಪು (false) ಮೌಲ್ಯ.",
		Example:   "ಇದು ಮುಗಿದಿದೆ = ತಪ್ಪು",
	},
	{
		Kind:      KindLiteral,
		Spellings: []Spelling{{Kanglish: "khali", Kannada: "ಖಾಲಿ"}},
		Signature: "khali",
		DescEn:    "Null / empty value (equivalent to None in Python).",
		DescKn:    "ಖಾಲಿ ಅಥವಾ ಯಾವುದೇ ಮೌಲ್ಯ ಇಲ್ಲ (None/null).",
		Example:   "ಇದು ಉತ್ತರ = ಖಾಲಿ",
	},

	// --- Built-ins (indices 0..18) ---
	{
		Kind:      KindBuiltin,
		Spellings: []Spelling{{Kanglish: "helu", Kannada: "ಹೇಳು"}},
		Signature: "helu(...values)",
		Params:    []string{"...values"},
		DescEn:    "Prints one or more values separated by spaces.",
		DescKn:    "ಒಂದು ಅಥವಾ ಹೆಚ್ಚು ಮೌಲ್ಯಗಳನ್ನು ಪರದೆಯ ಮೇಲೆ ತೋರಿಸುತ್ತದೆ (print).",
		Example:   "ಹೇಳು(\"ನಮಸ್ಕಾರ\", \"ಕರ್ನಾಟಕ!\")",
	},
	{
		Kind:      KindBuiltin,
		Spellings: []Spelling{{Kanglish: "kelu", Kannada: "ಕೇಳು"}},
		Signature: "kelu(prompt?)",
		Params:    []string{"prompt?"},
		DescEn:    "Displays an optional prompt and reads a line of text from the user.",
		DescKn:    "ಬಳಕೆದಾರರಿಂದ ಇನ್‌ಪುಟ್ ಪಡೆಯುತ್ತದೆ (input).",
		Example:   "ಇದು ಹೆಸರು = ಕೇಳು(\"ನಿಮ್ಮ ಹೆಸರು? \")",
	},
	{
		Kind:      KindBuiltin,
		Spellings: []Spelling{{Kanglish: "udda", Kannada: "ಉದ್ದ"}},
		Signature: "udda(value)",
		Params:    []string{"value"},
		DescEn:    "Returns the length of a string (by Kannada aksharas), list, or dictionary.",
		DescKn:    "ಪದದ ಅಕ್ಷರಗಳ ಸಂಖ್ಯೆ, ಪಟ್ಟಿ ಅಥವಾ ಶಬ್ದಕೋಶದ ಉದ್ದವನ್ನು ನೀಡುತ್ತದೆ (len).",
		Example:   "ಉದ್ದ(\"ಕನ್ನಡ\")  # 3",
	},
	{
		Kind:      KindBuiltin,
		Spellings: []Spelling{{Kanglish: "shreni", Kannada: "ಶ್ರೇಣಿ"}},
		Signature: "shreni(start?, stop, step?)",
		Params:    []string{"start_or_stop", "stop?", "step?"},
		DescEn:    "Generates a list of numbers from start (default 0) up to stop (exclusive).",
		DescKn:    "ಸಂಖ್ಯೆಗಳ ಶ್ರೇಣಿಯ ಪಟ್ಟಿಯನ್ನು ತಯಾರಿಸುತ್ತದೆ (range).",
		Example:   "ಪ್ರತಿ i ಒಳಗೆ ಶ್ರೇಣಿ(1, 6):\n    ಹೇಳು(i)",
	},
	{
		Kind:      KindBuiltin,
		Spellings: []Spelling{{Kanglish: "sankhye", Kannada: "ಸಂಖ್ಯೆ"}},
		Signature: "sankhye(value)",
		Params:    []string{"value"},
		DescEn:    "Converts a string (including Kannada digits ೦-೯) or boolean to a number.",
		DescKn:    "ಪದ (ಕನ್ನಡ ಅಂಕಿ ೦-೯ ಸೇರಿ) ಅಥವಾ ಮೌಲ್ಯವನ್ನು ಸಂಖ್ಯೆಯಾಗಿ ಬದಲಾಯಿಸುತ್ತದೆ.",
		Example:   "ಸಂಖ್ಯೆ(\"೨೫\")  # 25",
	},
	{
		Kind:      KindBuiltin,
		Spellings: []Spelling{{Kanglish: "pada", Kannada: "ಪದ"}},
		Signature: "pada(value)",
		Params:    []string{"value"},
		DescEn:    "Converts any value to its string representation.",
		DescKn:    "ಯಾವುದೇ ಮೌಲ್ಯವನ್ನು ಪದವಾಗಿ (string) ಬದಲಾಯಿಸುತ್ತದೆ.",
		Example:   "ಪದ(42)  # \"42\"",
	},
	{
		Kind:      KindBuiltin,
		Spellings: []Spelling{{Kanglish: "vidha", Kannada: "ವಿಧ"}},
		Signature: "vidha(value)",
		Params:    []string{"value"},
		DescEn:    "Returns the type name of a value (sankhye, pada, tarka, patti, shabdakosha, kelsa, khali).",
		DescKn:    "ಮೌಲ್ಯದ ವಿಧವನ್ನು (type) ಪದವಾಗಿ ಹಿಂತಿರುಗಿಸುತ್ತದೆ.",
		Example:   "ವಿಧ(10)  # \"sankhye\"",
	},
	{
		Kind:      KindBuiltin,
		Spellings: []Spelling{{Kanglish: "serisu", Kannada: "ಸೇರಿಸು"}},
		Signature: "serisu(list, item)",
		Params:    []string{"list", "item"},
		DescEn:    "Appends an item to the end of a list and returns the new length.",
		DescKn:    "ಪಟ್ಟಿಯ ಕೊನೆಗೆ ಹೊಸ ಅಂಶವನ್ನು ಸೇರಿಸಿ ಹೊಸ ಉದ್ದವನ್ನು ನೀಡುತ್ತದೆ.",
		Example:   "ಸೇರಿಸು(ಅಂಕಗಳು, 95)",
	},
	{
		Kind:      KindBuiltin,
		Spellings: []Spelling{{Kanglish: "tege", Kannada: "ತೆಗೆ"}},
		Signature: "tege(list, index?)",
		Params:    []string{"list", "index?"},
		DescEn:    "Removes and returns the last element (or element at index) from a list.",
		DescKn:    "ಪಟ್ಟಿಯಿಂದ ಕೊನೆಯ ಅಥವಾ ನಿರ್ದಿಷ್ಟ ಇಂಡೆಕ್ಸ್‌ನ ಅಂಶವನ್ನು ತೆಗೆದು ಹಿಂತಿರುಗಿಸುತ್ತದೆ.",
		Example:   "ತೆಗೆ(ಪಟ್ಟಿ)",
	},
	{
		Kind:      KindBuiltin,
		Spellings: []Spelling{{Kanglish: "purnanka", Kannada: "ಪೂರ್ಣಾಂಕ"}},
		Signature: "purnanka(number)",
		Params:    []string{"number"},
		DescEn:    "Truncates a number toward zero to an integer.",
		DescKn:    "ದಶಮಾಂಶ ಸಂಖ್ಯೆಯನ್ನು ಪೂರ್ಣಾಂಕವಾಗಿ (integer) ಬದಲಾಯಿಸುತ್ತದೆ.",
		Example:   "ಪೂರ್ಣಾಂಕ(3.9)  # 3",
	},
	{
		Kind:      KindBuiltin,
		Spellings: []Spelling{{Kanglish: "dodda", Kannada: "ದೊಡ್ಡ"}},
		Signature: "dodda(list | ...numbers)",
		Params:    []string{"list_or_numbers"},
		DescEn:    "Returns the largest number from arguments or a list.",
		DescKn:    "ನೀಡಿದ ಸಂಖ್ಯೆಗಳಲ್ಲಿ ಅಥವಾ ಪಟ್ಟಿಯಲ್ಲಿ ಅತಿ ದೊಡ್ಡ ಸಂಖ್ಯೆಯನ್ನು ನೀಡುತ್ತದೆ (max).",
		Example:   "ದೊಡ್ಡ([10, 42, 7])  # 42",
	},
	{
		Kind:      KindBuiltin,
		Spellings: []Spelling{{Kanglish: "chikka", Kannada: "ಚಿಕ್ಕ"}},
		Signature: "chikka(list | ...numbers)",
		Params:    []string{"list_or_numbers"},
		DescEn:    "Returns the smallest number from arguments or a list.",
		DescKn:    "ನೀಡಿದ ಸಂಖ್ಯೆಗಳಲ್ಲಿ ಅಥವಾ ಪಟ್ಟಿಯಲ್ಲಿ ಅತಿ ಚಿಕ್ಕ ಸಂಖ್ಯೆಯನ್ನು ನೀಡುತ್ತದೆ (min).",
		Example:   "ಚಿಕ್ಕ([10, 42, 7])  # 7",
	},
	{
		Kind:      KindBuiltin,
		Spellings: []Spelling{{Kanglish: "motta", Kannada: "ಮೊತ್ತ"}},
		Signature: "motta(list)",
		Params:    []string{"list"},
		DescEn:    "Returns the sum of all numbers in a list.",
		DescKn:    "ಪಟ್ಟಿಯಲ್ಲಿರುವ ಎಲ್ಲಾ ಸಂಖ್ಯೆಗಳ ಒಟ್ಟು ಮೊತ್ತವನ್ನು ನೀಡುತ್ತದೆ (sum).",
		Example:   "ಮೊತ್ತ([10, 20, 30])  # 60",
	},
	{
		Kind:      KindBuiltin,
		Spellings: []Spelling{{Kanglish: "vibhajisu", Kannada: "ವಿಭಜಿಸು"}},
		Signature: "vibhajisu(str, sep?)",
		Params:    []string{"str", "sep?"},
		DescEn:    "Splits a string by separator (or whitespace if omitted) into a list.",
		DescKn:    "ಪದವನ್ನು ವಿಭಜಿಸಿ ಪಟ್ಟಿಯಾಗಿ (list) ನೀಡುತ್ತದೆ (split).",
		Example:   "ವಿಭಜಿಸು(\"a,b,c\", \",\")",
	},
	{
		Kind:      KindBuiltin,
		Spellings: []Spelling{{Kanglish: "jodisu", Kannada: "ಜೋಡಿಸು"}},
		Signature: "jodisu(list, sep?)",
		Params:    []string{"list", "sep?"},
		DescEn:    "Joins list items into a single string with an optional separator.",
		DescKn:    "ಪಟ್ಟಿಯ ಅಂಶಗಳನ್ನು ಒಂದೇ ಪದವಾಗಿ ಜೋಡಿಸುತ್ತದೆ (join).",
		Example:   "ಜೋಡಿಸು([\"ನಮ್ಮ\", \"ಕನ್ನಡ\"], \" \")",
	},
	{
		Kind:      KindBuiltin,
		Spellings: []Spelling{{Kanglish: "badalisu", Kannada: "ಬದಲಿಸು"}},
		Signature: "badalisu(str, old, new)",
		Params:    []string{"str", "old", "new"},
		DescEn:    "Replaces all occurrences of 'old' with 'new' in a string.",
		DescKn:    "ಪದದಲ್ಲಿರುವ ಒಂದು ಭಾಗವನ್ನು ಹೊಸ ಪದದಿಂದ ಬದಲಾಯಿಸುತ್ತದೆ (replace).",
		Example:   "ಬದಲಿಸು(\"ಹಲೋ ಜಗತ್ತು\", \"ಜಗತ್ತು\", \"ಕರ್ನಾಟಕ\")",
	},
	{
		Kind:      KindBuiltin,
		Spellings: []Spelling{{Kanglish: "ultha", Kannada: "ಉಲ್ಟಾ"}},
		Signature: "ultha(str | list)",
		Params:    []string{"value"},
		DescEn:    "Reverses a string (preserving Kannada aksharas) or returns a reversed copy of a list.",
		DescKn:    "ಪದವನ್ನು (ಕನ್ನಡ ಅಕ್ಷರಗಳನ್ನು ಉಳಿಸಿ) ಅಥವಾ ಪಟ್ಟಿಯನ್ನು ಉಲ್ಟಾ ಮಾಡುತ್ತದೆ (reverse).",
		Example:   "ಉಲ್ಟಾ(\"ಕನ್ನಡ\")  # \"ಡನ್ನಕ\"",
	},
	{
		Kind:      KindBuiltin,
		Spellings: []Spelling{{Kanglish: "kramabaddha", Kannada: "ಕ್ರಮಬದ್ಧ"}},
		Signature: "kramabaddha(list)",
		Params:    []string{"list"},
		DescEn:    "Returns a new sorted copy of a list of numbers or strings.",
		DescKn:    "ಸಂಖ್ಯೆಗಳ ಅಥವಾ ಪದಗಳ ಪಟ್ಟಿಯನ್ನು ಏರಿಕೆ ಕ್ರಮದಲ್ಲಿ ಜೋಡಿಸಿ ಹೊಸ ಪಟ್ಟಿ ನೀಡುತ್ತದೆ (sort).",
		Example:   "ಕ್ರಮಬದ್ಧ([3, 1, 2])  # [1, 2, 3]",
	},
	{
		Kind:      KindBuiltin,
		Spellings: []Spelling{{Kanglish: "yadrichhika", Kannada: "ಯಾದೃಚ್ಛಿಕ"}},
		Signature: "yadrichhika(min, max)",
		Params:    []string{"min", "max"},
		DescEn:    "Returns a random integer between min and max (inclusive).",
		DescKn:    "min ಮತ್ತು max ನಡುವಿನ ಯಾದೃಚ್ಛಿಕ ಪೂರ್ಣಾಂಕವನ್ನು ನೀಡುತ್ತದೆ (random).",
		Example:   "ಯಾದೃಚ್ಛಿಕ(1, 20)",
	},
}

var byWordIndex map[string]*Entry
var spellingIndex map[string]Spelling

func init() {
	byWordIndex = make(map[string]*Entry, len(Catalog)*4)
	spellingIndex = make(map[string]Spelling, len(Catalog)*4)
	for i := range Catalog {
		e := &Catalog[i]
		for _, sp := range e.Spellings {
			kEn := textutil.NormalizeKannadaNFC(sp.Kanglish)
			kKn := textutil.NormalizeKannadaNFC(sp.Kannada)
			normSp := Spelling{Kanglish: kEn, Kannada: kKn}
			byWordIndex[kEn] = e
			byWordIndex[kKn] = e
			spellingIndex[kEn] = normSp
			spellingIndex[kKn] = normSp
		}
	}
}

// ByWord looks up any Kanglish or Kannada spelling (NFC-normalized).
func ByWord(w string) (*Entry, bool) {
	e, ok := byWordIndex[textutil.NormalizeKannadaNFC(w)]
	return e, ok
}

// TranslateWord converts a known keyword, literal, or built-in spelling
// between Kanglish and Kannada while preserving 1:1 aliases.
func TranslateWord(w string, toKannada bool) (string, bool) {
	sp, ok := spellingIndex[textutil.NormalizeKannadaNFC(w)]
	if !ok {
		return "", false
	}
	if toKannada {
		return sp.Kannada, true
	}
	return sp.Kanglish, true
}
