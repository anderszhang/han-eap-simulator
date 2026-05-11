package secs

import (
	"database/sql"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/arloliu/go-secs/hsms"
	"github.com/arloliu/go-secs/secs2"
)

type ChecklistAnnotations struct {
	CEIDNames  map[int]string
	RPTIDNames map[int]string
	RPTIDLinks map[int][]string
	ValueMaps  map[string]map[string]string
}

func LoadAnnotationsFromDB(db *sql.DB, checklistID int) (*ChecklistAnnotations, error) {
	ann := &ChecklistAnnotations{
		CEIDNames:  make(map[int]string),
		RPTIDNames: make(map[int]string),
		RPTIDLinks: make(map[int][]string),
		ValueMaps:  make(map[string]map[string]string),
	}

	ceidRows, err := db.Query("SELECT ceid, name FROM checklist_ceids WHERE checklist_id = ?", checklistID)
	if err != nil {
		return nil, fmt.Errorf("load ceids: %w", err)
	}
	defer ceidRows.Close()
	for ceidRows.Next() {
		var ceid int
		var name string
		if err := ceidRows.Scan(&ceid, &name); err != nil {
			continue
		}
		ann.CEIDNames[ceid] = name
	}

	rptidRows, err := db.Query("SELECT rptid, name, links FROM checklist_rptids WHERE checklist_id = ?", checklistID)
	if err != nil {
		return nil, fmt.Errorf("load rptids: %w", err)
	}
	defer rptidRows.Close()
	for rptidRows.Next() {
		var rptid int
		var name, links string
		if err := rptidRows.Scan(&rptid, &name, &links); err != nil {
			continue
		}
		ann.RPTIDNames[rptid] = name
		if links != "" {
			parts := strings.Split(links, ",")
			vidNames := make([]string, 0, len(parts))
			for _, p := range parts {
				p = strings.TrimSpace(p)
				if p != "" {
					vidNames = append(vidNames, p)
				}
			}
			ann.RPTIDLinks[rptid] = vidNames
		}
	}

	vmRows, err := db.Query("SELECT vid_name, key, value FROM checklist_value_maps WHERE checklist_id = ?", checklistID)
	if err != nil {
		return nil, fmt.Errorf("load value_maps: %w", err)
	}
	defer vmRows.Close()
	for vmRows.Next() {
		var vidName, key, value string
		if err := vmRows.Scan(&vidName, &key, &value); err != nil {
			continue
		}
		if ann.ValueMaps[vidName] == nil {
			ann.ValueMaps[vidName] = make(map[string]string)
		}
		ann.ValueMaps[vidName][key] = value
	}

	return ann, nil
}

func (a *ChecklistAnnotations) AnnotateS6F11Body(root secs2.Item) string {
	// S6F11 body: L[DATAID, CEID, L[report...]]
	//   report: L[RPTID, L[var...]]
	if a == nil {
		return addSMLSpacing(root.ToSML())
	}

	children, err := root.ToList()
	if err != nil || len(children) < 3 {
		return addSMLSpacing(root.ToSML())
	}

	var sb strings.Builder
	sb.WriteString("<L\n")

	sb.WriteString(indentSMLBlock(addSMLSpacing(children[0].ToSML()), "\t", "") + "\n")

	ceidVal := itemToInt(children[1])
	ceidSML := addSMLSpacing(children[1].ToSML())
	ceidComment := ""
	if name, ok := a.CEIDNames[ceidVal]; ok {
		ceidComment = "  // " + name
	}
	sb.WriteString(indentSMLBlock(ceidSML, "\t", ceidComment) + "\n")

	// [2] Reports list
	reports, err := children[2].ToList()
	if err != nil {
		sb.WriteString(indentSMLBlock(addSMLSpacing(children[2].ToSML()), "\t", "") + "\n")
		sb.WriteString(">")
		return sb.String()
	}

	sb.WriteString("\t<L\n")
	for _, report := range reports {
		reportItems, err := report.ToList()
		if err != nil || len(reportItems) < 2 {
			sb.WriteString(indentSMLBlock(addSMLSpacing(report.ToSML()), "\t\t", "") + "\n")
			continue
		}

		sb.WriteString("\t\t<L\n")

		// [0] RPTID — annotate with RPTID name
		rptidVal := itemToInt(reportItems[0])
		rptidSML := addSMLSpacing(reportItems[0].ToSML())
		rptidComment := ""
		if name, ok := a.RPTIDNames[rptidVal]; ok {
			rptidComment = "  // " + name
		}
		sb.WriteString(indentSMLBlock(rptidSML, "\t\t\t", rptidComment) + "\n")

		// [1] Variable values list
		vars, err := reportItems[1].ToList()
		if err != nil {
			sb.WriteString(indentSMLBlock(addSMLSpacing(reportItems[1].ToSML()), "\t\t\t", "") + "\n")
			sb.WriteString("\t\t>\n")
			continue
		}

		vidNames := a.RPTIDLinks[rptidVal]
		sb.WriteString("\t\t\t<L\n")
		for j, v := range vars {
			varSML := addSMLSpacing(v.ToSML())
			comment := ""
			if j < len(vidNames) && vidNames[j] != "" {
				vidName := vidNames[j]
				comment = "  // " + vidName
				if vm, ok := a.ValueMaps[vidName]; ok {
					rawVal := extractItemValue(v)
					if desc, ok := vm[rawVal]; ok {
						comment += "  " + rawVal + "-" + desc
					}
				}
			}
			sb.WriteString(indentSMLBlock(varSML, "\t\t\t\t", comment) + "\n")
		}
		sb.WriteString("\t\t\t>\n")

		sb.WriteString("\t\t>\n")
	}
	sb.WriteString("\t>\n")

	sb.WriteString(">")
	return sb.String()
}

func (a *ChecklistAnnotations) AnnotateS6F11(rawHex string) string {
	cleaned := strings.ReplaceAll(rawHex, " ", "")
	data, err := decodeHex(cleaned)
	if err != nil || len(data) < 14 {
		return ""
	}

	msg, err := hsms.DecodeHSMSMessage(data)
	if err != nil {
		return ""
	}

	dm, ok := msg.(*hsms.DataMessage)
	if !ok || dm.Item() == nil {
		return ""
	}

	var sb strings.Builder
	sb.WriteString("S6F11")
	if hasWaitBit(rawHex) {
		sb.WriteString(" W")
	}
	sb.WriteString("\n")
	sb.WriteString(a.AnnotateS6F11Body(dm.Item()))
	sb.WriteString("\n.")

	return sb.String()
}

func indentSMLBlock(sml, indent, comment string) string {
	sml = strings.TrimRight(sml, "\n")
	if sml == "" {
		return ""
	}

	lines := strings.Split(sml, "\n")
	if comment != "" {
		for i := len(lines) - 1; i >= 0; i-- {
			if strings.TrimSpace(lines[i]) != "" {
				lines[i] += comment
				break
			}
		}
	}

	for i, line := range lines {
		if line == "" {
			lines[i] = indent
			continue
		}
		lines[i] = indent + line
	}
	return strings.Join(lines, "\n")
}

func decodeHex(s string) ([]byte, error) {
	if len(s)%2 != 0 {
		return nil, fmt.Errorf("odd length hex string")
	}
	b := make([]byte, len(s)/2)
	for i := 0; i < len(s); i += 2 {
		hi := hexDigit(s[i])
		lo := hexDigit(s[i+1])
		if hi == -1 || lo == -1 {
			return nil, fmt.Errorf("invalid hex digit")
		}
		b[i/2] = byte(hi<<4 | lo)
	}
	return b, nil
}

func hexDigit(c byte) int {
	switch {
	case c >= '0' && c <= '9':
		return int(c - '0')
	case c >= 'a' && c <= 'f':
		return int(c - 'a' + 10)
	case c >= 'A' && c <= 'F':
		return int(c - 'A' + 10)
	default:
		return -1
	}
}

var smlValueRe = regexp.MustCompile(`<\w+\s*(?:\[\d+\])?\s+(-?\d+)>`)

func itemToInt(item secs2.Item) int {
	if item == nil {
		return -1
	}
	sml := item.ToSML()
	matches := smlValueRe.FindStringSubmatch(sml)
	if len(matches) > 1 {
		n, _ := strconv.Atoi(matches[1])
		return n
	}
	return -1
}
