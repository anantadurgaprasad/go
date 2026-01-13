package kindergarten

// Define the Garden type here.
import (
	"errors"
	"slices"
	"strings"
)

var (
	MismatchedRows        = errors.New("Mismatched Rows")
	OddNumberCups         = errors.New("Odd Number of Cups")
	InvalidFormat         = errors.New("Invalid Format")
	DuplicateChildren     = errors.New("Duplicate Children Exists")
	NoPlantData           = errors.New("Can't Deduce Child Plants from Diagram")
	InvalidCupCode        = errors.New("No Plant exists with given Code")
	InvalidRowstoChildren = errors.New("Mismatch between Diagram Plant Count and Children Count")
)

// The diagram argument starts each row with a '\n'.  This allows Go's
// raw string literals to present diagrams in source code nicely as two
// rows flush left, for example,
//
//	diagram := `
//	VVCCGG
//	VVCCGG`
type Garden struct {
	childgarden map[string][]string
}

var plant = map[string]string{
	"G": "grass",
	"C": "clover",
	"R": "radishes",
	"V": "violets",
}

func FilteredDiagram(diagram string, children []string) ([]string, error) {
	splitDiagram := strings.Split(strings.TrimSpace(diagram), "\n")
	// Invalid Format Validation
	if len(splitDiagram) != 2 || !strings.HasPrefix(diagram, "\n") {
		return []string{}, InvalidFormat
	}
	splitDiagram[0] = strings.TrimSpace(splitDiagram[0])
	splitDiagram[1] = strings.TrimSpace(splitDiagram[1])
	// Mismatched Rows
	if len(splitDiagram[0]) != len(splitDiagram[1]) {
		return []string{}, MismatchedRows
	}

	// Odd Number of Cups
	if len(splitDiagram[0])%2 == 1 || len(splitDiagram[1])%2 == 1 {
		return []string{}, OddNumberCups
	}
	// Mismatch bewteen rows and children
	if len(splitDiagram[0]) != len(children)*2 && len(splitDiagram[1]) != len(children)*2 {
		return []string{}, InvalidRowstoChildren
	}
	return splitDiagram, nil
}
func NewGarden(diagram string, children []string) (*Garden, error) {

	TrimmedDiagram, err := FilteredDiagram(diagram, children)
	if err != nil {
		return &Garden{}, err
	}
	sortedChildren := slices.Clone(children)
	childgarden := make(map[string][]string)
	slices.Sort(sortedChildren)
	for ind, child := range sortedChildren {
		_, ok := childgarden[child]
		if ok {
			return &Garden{}, DuplicateChildren
		}
		firstplant, ok1 := plant[string(TrimmedDiagram[0][ind*2])]
		secondplant, ok2 := plant[string(TrimmedDiagram[0][ind*2+1])]
		thirdplant, ok3 := plant[string(TrimmedDiagram[1][ind*2])]
		forthplant, ok4 := plant[string(TrimmedDiagram[1][ind*2+1])]
		if ok1 && ok2 && ok3 && ok4 {
			childgarden[child] = []string{
				firstplant, secondplant,
				thirdplant, forthplant,
			}
		} else {
			return &Garden{}, InvalidCupCode
		}
	}
	return &Garden{childgarden}, nil
	panic("Please implement the NewGarden function")
}

func (g *Garden) Plants(child string) ([]string, bool) {
	childgarden := g.childgarden
	result, ok := childgarden[child]
	return result, ok
	panic("Please implement the Plants function")
}
