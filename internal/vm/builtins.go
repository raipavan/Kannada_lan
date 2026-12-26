package vm

import (
	"fmt"
	"math"
	"math/rand/v2"
	"slices"
	"strconv"
	"strings"

	"github.com/namma-kannada/namma/internal/object"
	"github.com/namma-kannada/namma/internal/textutil"
)

const maxShreniSize = 100_000

type Host struct {
	OnPrint func(text string)
	OnInput func(prompt string) (string, error)
}

func defaultHost() Host {
	return Host{
		OnPrint: func(text string) {
			fmt.Println(text)
		},
		OnInput: func(prompt string) (string, error) {
			return "", fmt.Errorf("input ('kelu()') is not configured in this host")
		},
	}
}

func buildBuiltins(host Host) []*object.Builtin {
	return []*object.Builtin{
		// 0: helu / ಹೇಳು
		{
			Name: "helu/ಹೇಳು",
			Fn: func(args []object.Object) (object.Object, string, string) {
				parts := make([]string, len(args))
				for i, a := range args {
					parts[i] = a.Inspect()
				}
				host.OnPrint(strings.Join(parts, " "))
				return object.NULL, "", ""
			},
		},
		// 1: kelu / ಕೇಳು
		{
			Name: "kelu/ಕೇಳು",
			Fn: func(args []object.Object) (object.Object, string, string) {
				if len(args) > 1 {
					return nil,
						fmt.Sprintf("'ಕೇಳು()' / 'kelu()' ಗರಿಷ್ಠ 1 ಸಂದೇಶವನ್ನು ಮಾತ್ರ ತೆಗೆದುಕೊಳ್ಳುತ್ತದೆ (ನೀಡಿದ್ದು %d).", len(args)),
						fmt.Sprintf("'kelu()' accepts at most 1 prompt argument (got %d).", len(args))
				}
				prompt := ""
				if len(args) == 1 {
					prompt = args[0].Inspect()
				}
				val, err := host.OnInput(prompt)
				if err != nil {
					return nil,
						fmt.Sprintf("ಇನ್‌ಪುಟ್ ಓದಲು ಸಾಧ್ಯವಾಗಲಿಲ್ಲ: %v", err),
						fmt.Sprintf("Failed to read input: %v", err)
				}
				return &object.String{Value: val}, "", ""
			},
		},
		// 2: udda / ಉದ್ದ
		{
			Name: "udda/ಉದ್ದ",
			Fn: func(args []object.Object) (object.Object, string, string) {
				if len(args) != 1 {
					return nil,
						fmt.Sprintf("'ಉದ್ದ()' / 'udda()' ಗೆ ಸರಿಯಾಗಿ 1 ಮೌಲ್ಯ ಬೇಕು (ನೀಡಿದ್ದು %d).", len(args)),
						fmt.Sprintf("'udda()' expects exactly 1 argument (got %d).", len(args))
				}
				switch v := args[0].(type) {
				case *object.String:
					return &object.Number{Value: float64(textutil.CountGraphemes(v.Value))}, "", ""
				case *object.List:
					return &object.Number{Value: float64(len(v.Elements))}, "", ""
				case *object.Dict:
					return &object.Number{Value: float64(len(v.Keys))}, "", ""
				default:
					return nil,
						"'ಉದ್ದ()' / 'udda()' ಅನ್ನು ಪದ, ಪಟ್ಟಿ ಅಥವಾ ಶಬ್ದಕೋಶಕ್ಕೆ ಮಾತ್ರ ಬಳಸಬಹುದು.",
						"'udda()' can only be used on a string, list, or dictionary."
				}
			},
		},
		// 3: shreni / ಶ್ರೇಣಿ
		{
			Name: "shreni/ಶ್ರೇಣಿ",
			Fn: func(args []object.Object) (object.Object, string, string) {
				if len(args) < 1 || len(args) > 3 {
					return nil,
						fmt.Sprintf("'ಶ್ರೇಣಿ()' / 'shreni()' ಗೆ 1, 2 ಅಥವಾ 3 ಸಂಖ್ಯೆಗಳು ಬೇಕು (ನೀಡಿದ್ದು %d).", len(args)),
						fmt.Sprintf("'shreni()' expects 1 to 3 numeric arguments (got %d).", len(args))
				}
				nums := make([]float64, len(args))
				for i, a := range args {
					n, ok := a.(*object.Number)
					if !ok {
						return nil,
							"'ಶ್ರೇಣಿ()' / 'shreni()' ಗೆ ಸಂಖ್ಯೆಗಳನ್ನು ಮಾತ್ರ ನೀಡಬೇಕು.",
							"'shreni()' arguments must be numbers."
					}
					nums[i] = n.Value
				}
				start, stop, step := 0.0, 0.0, 1.0
				switch len(nums) {
				case 1:
					stop = nums[0]
				case 2:
					start, stop = nums[0], nums[1]
				case 3:
					start, stop, step = nums[0], nums[1], nums[2]
				}
				if step == 0 {
					return nil,
						"'ಶ್ರೇಣಿ()' / 'shreni()' ನ ಹಂತ (step) 0 ಆಗಿರಲು ಸಾಧ್ಯವಿಲ್ಲ.",
						"'shreni()' step argument cannot be 0."
				}
				var elems []object.Object
				if step > 0 {
					for i := start; i < stop; i += step {
						if len(elems) >= maxShreniSize {
							return nil,
								fmt.Sprintf("'ಶ್ರೇಣಿ()' ಗಾತ್ರ ಮಿತಿ (%d) ಮೀರಿದೆ.", maxShreniSize),
								fmt.Sprintf("'shreni()' exceeded maximum allowed length (%d).", maxShreniSize)
						}
						elems = append(elems, &object.Number{Value: i})
					}
				} else {
					for i := start; i > stop; i += step {
						if len(elems) >= maxShreniSize {
							return nil,
								fmt.Sprintf("'ಶ್ರೇಣಿ()' ಗಾತ್ರ ಮಿತಿ (%d) ಮೀರಿದೆ.", maxShreniSize),
								fmt.Sprintf("'shreni()' exceeded maximum allowed length (%d).", maxShreniSize)
						}
						elems = append(elems, &object.Number{Value: i})
					}
				}
				return &object.List{Elements: elems}, "", ""
			},
		},
		// 4: sankhye / ಸಂಖ್ಯೆ
		{
			Name: "sankhye/ಸಂಖ್ಯೆ",
			Fn: func(args []object.Object) (object.Object, string, string) {
				if len(args) != 1 {
					return nil,
						fmt.Sprintf("'ಸಂಖ್ಯೆ()' / 'sankhye()' ಗೆ ಸರಿಯಾಗಿ 1 ಮೌಲ್ಯ ಬೇಕು (ನೀಡಿದ್ದು %d).", len(args)),
						fmt.Sprintf("'sankhye()' expects exactly 1 argument (got %d).", len(args))
				}
				switch v := args[0].(type) {
				case *object.Number:
					return v, "", ""
				case *object.Bool:
					if v.Value {
						return &object.Number{Value: 1}, "", ""
					}
					return &object.Number{Value: 0}, "", ""
				case *object.String:
					norm := textutil.NormalizeKannadaDigits(strings.TrimSpace(v.Value))
					if norm == "" {
						return nil,
							fmt.Sprintf("'%s' ಅನ್ನು ಸಂಖ್ಯೆಯಾಗಿ ಬದಲಾಯಿಸಲು ಸಾಧ್ಯವಿಲ್ಲ.", v.Value),
							fmt.Sprintf("Cannot convert '%s' to a number.", v.Value)
					}
					num, err := strconv.ParseFloat(norm, 64)
					if err != nil {
						return nil,
							fmt.Sprintf("'%s' ಅನ್ನು ಸಂಖ್ಯೆಯಾಗಿ ಬದಲಾಯಿಸಲು ಸಾಧ್ಯವಿಲ್ಲ.", v.Value),
							fmt.Sprintf("Cannot convert '%s' to a number.", v.Value)
					}
					return &object.Number{Value: num}, "", ""
				default:
					return nil,
						"ಈ ಮೌಲ್ಯವನ್ನು ಸಂಖ್ಯೆಯಾಗಿ ಬದಲಾಯಿಸಲು ಸಾಧ್ಯವಿಲ್ಲ.",
						fmt.Sprintf("Cannot convert value of type '%s' to a number.", v.Type())
				}
			},
		},
		// 5: pada / ಪದ
		{
			Name: "pada/ಪದ",
			Fn: func(args []object.Object) (object.Object, string, string) {
				if len(args) != 1 {
					return nil,
						fmt.Sprintf("'ಪದ()' / 'pada()' ಗೆ ಸರಿಯಾಗಿ 1 ಮೌಲ್ಯ ಬೇಕು (ನೀಡಿದ್ದು %d).", len(args)),
						fmt.Sprintf("'pada()' expects exactly 1 argument (got %d).", len(args))
				}
				return &object.String{Value: args[0].Inspect()}, "", ""
			},
		},
		// 6: vidha / ವಿಧ
		{
			Name: "vidha/ವಿಧ",
			Fn: func(args []object.Object) (object.Object, string, string) {
				if len(args) != 1 {
					return nil,
						fmt.Sprintf("'ವಿಧ()' / 'vidha()' ಗೆ ಸರಿಯಾಗಿ 1 ಮೌಲ್ಯ ಬೇಕು (ನೀಡಿದ್ದು %d).", len(args)),
						fmt.Sprintf("'vidha()' expects exactly 1 argument (got %d).", len(args))
				}
				t := string(args[0].Type())
				if t == "closure" {
					t = "kelsa"
				}
				return &object.String{Value: t}, "", ""
			},
		},
		// 7: serisu / ಸೇರಿಸು
		{
			Name: "serisu/ಸೇರಿಸು",
			Fn: func(args []object.Object) (object.Object, string, string) {
				if len(args) != 2 {
					return nil,
						fmt.Sprintf("'ಸೇರಿಸು(ಪಟ್ಟಿ, ಮೌಲ್ಯ)' ಗೆ 2 ಮೌಲ್ಯಗಳು ಬೇಕು (ನೀಡಿದ್ದು %d).", len(args)),
						fmt.Sprintf("'serisu(list, item)' expects 2 arguments (got %d).", len(args))
				}
				list, ok := args[0].(*object.List)
				if !ok {
					return nil,
						"'ಸೇರಿಸು()' ನ ಮೊದಲ ಮೌಲ್ಯ ಪಟ್ಟಿ (list) ಆಗಿರಬೇಕು.",
						"First argument to 'serisu()' must be a list."
				}
				list.Elements = append(list.Elements, args[1])
				return &object.Number{Value: float64(len(list.Elements))}, "", ""
			},
		},
		// 8: tege / ತೆಗೆ
		{
			Name: "tege/ತೆಗೆ",
			Fn: func(args []object.Object) (object.Object, string, string) {
				if len(args) < 1 || len(args) > 2 {
					return nil,
						fmt.Sprintf("'ತೆಗೆ(ಪಟ್ಟಿ, ಇಂಡೆಕ್ಸ್?)' ಗೆ 1 ಅಥವಾ 2 ಮೌಲ್ಯಗಳು ಬೇಕು (ನೀಡಿದ್ದು %d).", len(args)),
						fmt.Sprintf("'tege(list, index?)' expects 1 or 2 arguments (got %d).", len(args))
				}
				list, ok := args[0].(*object.List)
				if !ok {
					return nil,
						"'ತೆಗೆ()' ನ ಮೊದಲ ಮೌಲ್ಯ ಪಟ್ಟಿ (list) ಆಗಿರಬೇಕು.",
						"First argument to 'tege()' must be a list."
				}
				if len(list.Elements) == 0 {
					return nil,
						"ಖಾಲಿ ಪಟ್ಟಿಯಿಂದ ಮೌಲ್ಯವನ್ನು ತೆಗೆಯಲು ಸಾಧ್ಯವಿಲ್ಲ.",
						"Cannot remove an item from an empty list."
				}
				if len(args) == 1 {
					last := list.Elements[len(list.Elements)-1]
					list.Elements = list.Elements[:len(list.Elements)-1]
					return last, "", ""
				}
				num, ok := args[1].(*object.Number)
				if !ok || math.Trunc(num.Value) != num.Value {
					return nil,
						"'ತೆಗೆ()' ನ ಇಂಡೆಕ್ಸ್ ಪೂರ್ಣಾಂಕ ಸಂಖ್ಯೆಯಾಗಿರಬೇಕು.",
						"'tege()' index must be an integer."
				}
				rawIdx := int(num.Value)
				idx := rawIdx
				if idx < 0 {
					idx += len(list.Elements)
				}
				if idx < 0 || idx >= len(list.Elements) {
					return nil,
						fmt.Sprintf("ಪಟ್ಟಿ ಇಂಡೆಕ್ಸ್ %d ವ್ಯಾಪ್ತಿಯ ಹೊರಗಿದೆ.", rawIdx),
						fmt.Sprintf("List index %d out of range.", rawIdx)
				}
				val := list.Elements[idx]
				list.Elements = append(list.Elements[:idx], list.Elements[idx+1:]...)
				return val, "", ""
			},
		},
		// 9: purnanka / ಪೂರ್ಣಾಂಕ
		{
			Name: "purnanka/ಪೂರ್ಣಾಂಕ",
			Fn: func(args []object.Object) (object.Object, string, string) {
				if len(args) != 1 {
					return nil,
						"'ಪೂರ್ಣಾಂಕ()' / 'purnanka()' ಗೆ 1 ಸಂಖ್ಯೆ ಬೇಕು.",
						"'purnanka()' expects 1 numeric argument."
				}
				n, ok := args[0].(*object.Number)
				if !ok {
					return nil,
						"'ಪೂರ್ಣಾಂಕ()' / 'purnanka()' ಗೆ ಸಂಖ್ಯೆ ಬೇಕು.",
						"'purnanka()' argument must be a number."
				}
				return &object.Number{Value: math.Trunc(n.Value)}, "", ""
			},
		},
		// 10: dodda / ದೊಡ್ಡ
		{
			Name: "dodda/ದೊಡ್ಡ",
			Fn: func(args []object.Object) (object.Object, string, string) {
				nums, kn, en := extractNumbers("dodda", "ದೊಡ್ಡ", args)
				if kn != "" {
					return nil, kn, en
				}
				m := nums[0]
				for _, n := range nums[1:] {
					if n > m {
						m = n
					}
				}
				return &object.Number{Value: m}, "", ""
			},
		},
		// 11: chikka / ಚಿಕ್ಕ
		{
			Name: "chikka/ಚಿಕ್ಕ",
			Fn: func(args []object.Object) (object.Object, string, string) {
				nums, kn, en := extractNumbers("chikka", "ಚಿಕ್ಕ", args)
				if kn != "" {
					return nil, kn, en
				}
				m := nums[0]
				for _, n := range nums[1:] {
					if n < m {
						m = n
					}
				}
				return &object.Number{Value: m}, "", ""
			},
		},
		// 12: motta / ಮೊತ್ತ
		{
			Name: "motta/ಮೊತ್ತ",
			Fn: func(args []object.Object) (object.Object, string, string) {
				if len(args) != 1 {
					return nil,
						"'ಮೊತ್ತ(ಪಟ್ಟಿ)' / 'motta(list)' ಗೆ ಸಂಖ್ಯೆಗಳ ಪಟ್ಟಿ ಬೇಕು.",
						"'motta()' expects a list of numbers."
				}
				list, ok := args[0].(*object.List)
				if !ok {
					return nil,
						"'ಮೊತ್ತ(ಪಟ್ಟಿ)' / 'motta(list)' ಗೆ ಸಂಖ್ಯೆಗಳ ಪಟ್ಟಿ ಬೇಕು.",
						"'motta()' expects a list of numbers."
				}
				total := 0.0
				for _, el := range list.Elements {
					n, ok := el.(*object.Number)
					if !ok {
						return nil,
							"'ಮೊತ್ತ()' ಪಟ್ಟಿಯಲ್ಲಿ ಸಂಖ್ಯೆಗಳು ಮಾತ್ರ ಇರಬೇಕು.",
							"'motta()' list must contain only numbers."
					}
					total += n.Value
				}
				return &object.Number{Value: total}, "", ""
			},
		},
		// 13: vibhajisu / ವಿಭಜಿಸು
		{
			Name: "vibhajisu/ವಿಭಜಿಸು",
			Fn: func(args []object.Object) (object.Object, string, string) {
				if len(args) < 1 || len(args) > 2 {
					return nil,
						fmt.Sprintf("'ವಿಭಜಿಸು(ಪದ, ವಿಭಜಕ?)' / 'vibhajisu(str, sep?)' ಗೆ 1 ಅಥವಾ 2 ಮೌಲ್ಯಗಳು ಬೇಕು (ನೀಡಿದ್ದು %d).", len(args)),
						fmt.Sprintf("'vibhajisu(str, sep?)' expects 1 or 2 arguments (got %d).", len(args))
				}
				s, ok := args[0].(*object.String)
				if !ok {
					return nil,
						"'ವಿಭಜಿಸು()' / 'vibhajisu()' ನ ಮೊದಲ ಮೌಲ್ಯ ಪದ (string) ಆಗಿರಬೇಕು.",
						"First argument to 'vibhajisu()' must be a string."
				}
				var parts []string
				if len(args) == 1 {
					parts = strings.Fields(s.Value)
				} else {
					sep, ok := args[1].(*object.String)
					if !ok {
						return nil,
							"'ವಿಭಜಿಸು()' / 'vibhajisu()' ನ ಎರಡನೇ ಮೌಲ್ಯ (ವಿಭಜಕ) ಪದ (string) ಆಗಿರಬೇಕು.",
							"Second argument (separator) to 'vibhajisu()' must be a string."
					}
					parts = strings.Split(s.Value, sep.Value)
				}
				elems := make([]object.Object, len(parts))
				for i, p := range parts {
					elems[i] = &object.String{Value: p}
				}
				return &object.List{Elements: elems}, "", ""
			},
		},
		// 14: jodisu / ಜೋಡಿಸು
		{
			Name: "jodisu/ಜೋಡಿಸು",
			Fn: func(args []object.Object) (object.Object, string, string) {
				if len(args) < 1 || len(args) > 2 {
					return nil,
						fmt.Sprintf("'ಜೋಡಿಸು(ಪಟ್ಟಿ, ಜೋಡಕ?)' / 'jodisu(list, sep?)' ಗೆ 1 ಅಥವಾ 2 ಮೌಲ್ಯಗಳು ಬೇಕು (ನೀಡಿದ್ದು %d).", len(args)),
						fmt.Sprintf("'jodisu(list, sep?)' expects 1 or 2 arguments (got %d).", len(args))
				}
				list, ok := args[0].(*object.List)
				if !ok {
					return nil,
						"'ಜೋಡಿಸು()' / 'jodisu()' ನ ಮೊದಲ ಮೌಲ್ಯ ಪಟ್ಟಿ (list) ಆಗಿರಬೇಕು.",
						"First argument to 'jodisu()' must be a list."
				}
				sep := ""
				if len(args) == 2 {
					sepObj, ok := args[1].(*object.String)
					if !ok {
						return nil,
							"'ಜೋಡಿಸು()' / 'jodisu()' ನ ಎರಡನೇ ಮೌಲ್ಯ (ಜೋಡಕ) ಪದ (string) ಆಗಿರಬೇಕು.",
							"Second argument (separator) to 'jodisu()' must be a string."
					}
					sep = sepObj.Value
				}
				parts := make([]string, len(list.Elements))
				for i, el := range list.Elements {
					parts[i] = el.Inspect()
				}
				return &object.String{Value: strings.Join(parts, sep)}, "", ""
			},
		},
		// 15: badalisu / ಬದಲಿಸು
		{
			Name: "badalisu/ಬದಲಿಸು",
			Fn: func(args []object.Object) (object.Object, string, string) {
				if len(args) != 3 {
					return nil,
						fmt.Sprintf("'ಬದಲಿಸು(ಪದ, ಹಳೆಯದು, ಹೊಸದು)' / 'badalisu(str, old, new)' ಗೆ ಸರಿಯಾಗಿ 3 ಪದಗಳು ಬೇಕು (ನೀಡಿದ್ದು %d).", len(args)),
						fmt.Sprintf("'badalisu(str, old, new)' expects exactly 3 string arguments (got %d).", len(args))
				}
				s, ok1 := args[0].(*object.String)
				oldStr, ok2 := args[1].(*object.String)
				newStr, ok3 := args[2].(*object.String)
				if !ok1 || !ok2 || !ok3 {
					return nil,
						"'ಬದಲಿಸು()' / 'badalisu()' ನ ಎಲ್ಲಾ 3 ಮೌಲ್ಯಗಳು ಪದ (string) ಆಗಿರಬೇಕು.",
						"All 3 arguments to 'badalisu()' must be strings."
				}
				return &object.String{Value: strings.ReplaceAll(s.Value, oldStr.Value, newStr.Value)}, "", ""
			},
		},
		// 16: ultha / ಉಲ್ಟಾ
		{
			Name: "ultha/ಉಲ್ಟಾ",
			Fn: func(args []object.Object) (object.Object, string, string) {
				if len(args) != 1 {
					return nil,
						fmt.Sprintf("'ಉಲ್ಟಾ()' / 'ultha()' ಗೆ ಸರಿಯಾಗಿ 1 ಮೌಲ್ಯ ಬೇಕು (ನೀಡಿದ್ದು %d).", len(args)),
						fmt.Sprintf("'ultha()' expects exactly 1 argument (got %d).", len(args))
				}
				switch v := args[0].(type) {
				case *object.String:
					graphemes := textutil.SplitGraphemes(v.Value)
					var b strings.Builder
					b.Grow(len(v.Value))
					for i := len(graphemes) - 1; i >= 0; i-- {
						b.WriteString(graphemes[i])
					}
					return &object.String{Value: b.String()}, "", ""
				case *object.List:
					elems := make([]object.Object, len(v.Elements))
					for i, el := range v.Elements {
						elems[len(v.Elements)-1-i] = el
					}
					return &object.List{Elements: elems}, "", ""
				default:
					return nil,
						"'ಉಲ್ಟಾ()' / 'ultha()' ಅನ್ನು ಪದ ಅಥವಾ ಪಟ್ಟಿಗೆ ಮಾತ್ರ ಬಳಸಬಹುದು.",
						"'ultha()' can only be used on a string or list."
				}
			},
		},
		// 17: kramabaddha / ಕ್ರಮಬದ್ಧ
		{
			Name: "kramabaddha/ಕ್ರಮಬದ್ಧ",
			Fn: func(args []object.Object) (object.Object, string, string) {
				if len(args) != 1 {
					return nil,
						fmt.Sprintf("'ಕ್ರಮಬದ್ಧ(ಪಟ್ಟಿ)' / 'kramabaddha(list)' ಗೆ ಸರಿಯಾಗಿ 1 ಪಟ್ಟಿ ಬೇಕು (ನೀಡಿದ್ದು %d).", len(args)),
						fmt.Sprintf("'kramabaddha(list)' expects exactly 1 list argument (got %d).", len(args))
				}
				list, ok := args[0].(*object.List)
				if !ok {
					return nil,
						"'ಕ್ರಮಬದ್ಧ()' / 'kramabaddha()' ನ ಮೌಲ್ಯ ಪಟ್ಟಿ (list) ಆಗಿರಬೇಕು.",
						"Argument to 'kramabaddha()' must be a list."
				}
				if len(list.Elements) == 0 {
					return &object.List{Elements: []object.Object{}}, "", ""
				}
				switch list.Elements[0].(type) {
				case *object.Number:
					nums := make([]float64, len(list.Elements))
					for i, el := range list.Elements {
						n, ok := el.(*object.Number)
						if !ok {
							return nil,
								"'ಕ್ರಮಬದ್ಧ()' ಪಟ್ಟಿಯಲ್ಲಿ ಒಂದೇ ವಿಧದ ಮೌಲ್ಯಗಳು (ಎಲ್ಲಾ ಸಂಖ್ಯೆಗಳು ಅಥವಾ ಎಲ್ಲಾ ಪದಗಳು) ಇರಬೇಕು.",
								"'kramabaddha()' list must contain elements of the same sortable type (all numbers or all strings)."
						}
						nums[i] = n.Value
					}
					slices.Sort(nums)
					elems := make([]object.Object, len(nums))
					for i, n := range nums {
						elems[i] = &object.Number{Value: n}
					}
					return &object.List{Elements: elems}, "", ""
				case *object.String:
					strs := make([]string, len(list.Elements))
					for i, el := range list.Elements {
						s, ok := el.(*object.String)
						if !ok {
							return nil,
								"'ಕ್ರಮಬದ್ಧ()' ಪಟ್ಟಿಯಲ್ಲಿ ಒಂದೇ ವಿಧದ ಮೌಲ್ಯಗಳು (ಎಲ್ಲಾ ಸಂಖ್ಯೆಗಳು ಅಥವಾ ಎಲ್ಲಾ ಪದಗಳು) ಇರಬೇಕು.",
								"'kramabaddha()' list must contain elements of the same sortable type (all numbers or all strings)."
						}
						strs[i] = s.Value
					}
					slices.Sort(strs)
					elems := make([]object.Object, len(strs))
					for i, s := range strs {
						elems[i] = &object.String{Value: s}
					}
					return &object.List{Elements: elems}, "", ""
				default:
					return nil,
						"'ಕ್ರಮಬದ್ಧ()' ಸಂಖ್ಯೆಗಳು ಅಥವಾ ಪದಗಳ ಪಟ್ಟಿಯನ್ನು ಮಾತ್ರ ಕ್ರಮಬದ್ಧಗೊಳಿಸಬಲ್ಲದು.",
						"'kramabaddha()' can only sort a list of numbers or a list of strings."
				}
			},
		},
		// 18: yadrichhika / ಯಾದೃಚ್ಛಿಕ
		{
			Name: "yadrichhika/ಯಾದೃಚ್ಛಿಕ",
			Fn: func(args []object.Object) (object.Object, string, string) {
				if len(args) != 2 {
					return nil,
						fmt.Sprintf("'ಯಾದೃಚ್ಛಿಕ(ಕನಿಷ್ಠ, ಗರಿಷ್ಠ)' / 'yadrichhika(min, max)' ಗೆ ಸರಿಯಾಗಿ 2 ಪೂರ್ಣಾಂಕಗಳು ಬೇಕು (ನೀಡಿದ್ದು %d).", len(args)),
						fmt.Sprintf("'yadrichhika(min, max)' expects exactly 2 integer arguments (got %d).", len(args))
				}
				nMin, ok1 := args[0].(*object.Number)
				nMax, ok2 := args[1].(*object.Number)
				if !ok1 || !ok2 {
					return nil,
						"'ಯಾದೃಚ್ಛಿಕ()' / 'yadrichhika()' ಗೆ ಸಂಖ್ಯೆಗಳನ್ನು ಮಾತ್ರ ನೀಡಬೇಕು.",
						"'yadrichhika()' arguments must be numbers."
				}
				if math.IsNaN(nMin.Value) || math.IsInf(nMin.Value, 0) || math.Trunc(nMin.Value) != nMin.Value ||
					math.IsNaN(nMax.Value) || math.IsInf(nMax.Value, 0) || math.Trunc(nMax.Value) != nMax.Value {
					return nil,
						"'ಯಾದೃಚ್ಛಿಕ()' / 'yadrichhika()' ನ ಎರಡೂ ಮೌಲ್ಯಗಳು ಪೂರ್ಣಾಂಕಗಳಾಗಿರಬೇಕು.",
						"'yadrichhika()' arguments must be integers."
				}
				if nMin.Value > nMax.Value {
					return nil,
						fmt.Sprintf("'ಯಾದೃಚ್ಛಿಕ()' ನ ಕನಿಷ್ಠ ಮೌಲ್ಯ (%v) ಗರಿಷ್ಠ ಮೌಲ್ಯಕ್ಕಿಂತ (%v) ದೊಡ್ಡದಿರಲು ಸಾಧ್ಯವಿಲ್ಲ.", nMin.Value, nMax.Value),
						fmt.Sprintf("'yadrichhika()' min (%v) cannot be greater than max (%v).", nMin.Value, nMax.Value)
				}
				lo := int(nMin.Value)
				hi := int(nMax.Value)
				span := hi - lo + 1
				if span <= 0 {
					return nil,
						"'ಯಾದೃಚ್ಛಿಕ()' ನ ವ್ಯಾಪ್ತಿ ತುಂಬಾ ದೊಡ್ಡದಾಗಿದೆ.",
						"'yadrichhika()' range is too large."
				}
				return &object.Number{Value: float64(rand.IntN(span) + lo)}, "", ""
			},
		},
	}
}

func extractNumbers(kanglish, kn string, args []object.Object) ([]float64, string, string) {
	items := args
	if len(args) == 1 {
		if l, ok := args[0].(*object.List); ok {
			items = l.Elements
		}
	}
	if len(items) == 0 {
		return nil,
			fmt.Sprintf("'%s()' / '%s()' ಗೆ ಕನಿಷ್ಠ 1 ಸಂಖ್ಯೆ ಬೇಕು.", kn, kanglish),
			fmt.Sprintf("'%s()' expects at least 1 number.", kanglish)
	}
	out := make([]float64, len(items))
	for i, it := range items {
		n, ok := it.(*object.Number)
		if !ok {
			return nil,
				fmt.Sprintf("'%s()' / '%s()' ಸಂಖ್ಯೆಗಳ ಮೇಲೆ ಮಾತ್ರ ಕೆಲಸ ಮಾಡುತ್ತದೆ.", kn, kanglish),
				fmt.Sprintf("'%s()' accepts only numbers.", kanglish)
		}
		out[i] = n.Value
	}
	return out, "", ""
}
