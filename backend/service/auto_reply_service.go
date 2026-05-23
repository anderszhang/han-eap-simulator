package service

import (
	"database/sql"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"

	"github.com/arloliu/go-secs/hsms"
	"github.com/arloliu/go-secs/secs2"
	"github.com/arloliu/go-secs/sml"

	"hh_eap_simualator/models"
	"hh_eap_simualator/repository"
)

type AutoReplyService struct {
	repo *repository.AutoReplyRepository
}

func NewAutoReplyService(db *sql.DB) *AutoReplyService {
	return &AutoReplyService{repo: repository.NewAutoReplyRepository(db)}
}

func (s *AutoReplyService) GetAll(params models.AutoReplyQuery) ([]models.AutoReply, int, error) {
	if params.Page <= 0 {
		params.Page = 1
	}
	if params.PageSize <= 0 {
		params.PageSize = 10
	}
	return s.repo.GetAll(params)
}

func (s *AutoReplyService) GetByID(id int, userID int) (*models.AutoReply, error) {
	item, err := s.repo.GetByID(id, userID)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("auto reply not found")
		}
		return nil, err
	}
	return item, nil
}

func (s *AutoReplyService) Create(req *models.AutoReplyRequest, userID int) (int64, error) {
	item := &models.AutoReply{
		SxFy:      req.SxFy,
		Match:     req.Match,
		EngineID:  req.EngineID,
		Variables: req.Variables,
		SmlID:     req.SmlID,
		Reply:     req.Reply,
		UserID:    userID,
	}
	return s.repo.Create(item)
}

func (s *AutoReplyService) Update(id int, req *models.AutoReplyRequest, userID int) error {
	item := &models.AutoReply{
		ID:        id,
		SxFy:      req.SxFy,
		Match:     req.Match,
		EngineID:  req.EngineID,
		Variables: req.Variables,
		SmlID:     req.SmlID,
		Reply:     req.Reply,
	}
	item.UserID = userID
	return s.repo.Update(item)
}

func (s *AutoReplyService) Delete(id int, userID int) error {
	return s.repo.Delete(id, userID)
}

func (s *AutoReplyService) GetSmlContent(smlID int) (string, error) {
	return s.repo.GetSmlContent(smlID)
}

// ProcessAutoReply checks if an incoming message matches any auto-reply rule and returns the reply SML.
// Returns empty string and nil vars if no match.
func (s *AutoReplyService) ProcessAutoReply(engineID int, msg *hsms.DataMessage) (string, map[string]string, error) {
	sxFy := fmt.Sprintf("S%dF%d", msg.StreamCode(), msg.FunctionCode())

	rules, err := s.repo.FindBySxFy(sxFy, engineID)
	if err != nil {
		return "", nil, err
	}

	smlText := msg.ToSML()

	for _, rule := range rules {
		if !s.matchRule(rule.Match, smlText) {
			continue
		}

		vars := s.extractVariables(rule.Variables, smlText)

		replyTemplate := rule.Reply
		if replyTemplate == "" && rule.SmlID != nil {
			content, err := s.repo.GetSmlContent(*rule.SmlID)
			if err != nil {
				continue
			}
			replyTemplate = content
		}
		if replyTemplate == "" {
			continue
		}

		reply := s.replaceVariables(replyTemplate, vars)
		return reply, vars, nil
	}

	return "", nil, nil
}

// matchRule checks if the SML message matches the Match condition.
// Match format: "1=1429;2,0=PPME0009"  (index=value pairs separated by ;)
func (s *AutoReplyService) matchRule(matchCond string, smlText string) bool {
	if matchCond == "" {
		return true
	}
	conditions := strings.Split(matchCond, ";")
	for _, cond := range conditions {
		cond = strings.TrimSpace(cond)
		if cond == "" {
			continue
		}
		parts := strings.SplitN(cond, "=", 2)
		if len(parts) != 2 {
			continue
		}
		indexPath := strings.TrimSpace(parts[0])
		expectedValue := strings.TrimSpace(parts[1])
		actualValue := extractSMLValue(smlText, indexPath)
		if actualValue != expectedValue {
			return false
		}
	}
	return true
}

// extractVariables parses the Variables config and extracts values from SML.
// Variables format: "CarrierID=2,2,1,0;EventID=1,0"
func (s *AutoReplyService) extractVariables(variablesConfig string, smlText string) map[string]string {
	vars := make(map[string]string)
	if variablesConfig == "" {
		return vars
	}

	for _, varDef := range strings.Split(variablesConfig, ";") {
		varDef = strings.TrimSpace(varDef)
		if varDef == "" {
			continue
		}
		parts := strings.SplitN(varDef, "=", 2)
		if len(parts) != 2 {
			continue
		}
		varName := strings.TrimSpace(parts[0])
		indexPath := strings.TrimSpace(parts[1])
		vars[varName] = extractSMLValue(smlText, indexPath)
	}
	return vars
}

// replaceVariables replaces {VarName} placeholders in the reply template.
func (s *AutoReplyService) replaceVariables(template string, vars map[string]string) string {
	result := template
	for name, value := range vars {
		result = strings.ReplaceAll(result, "{"+name+"}", value)
	}
	return result
}

// extractSMLValue extracts a value from SML text at the given index path.
// indexPath is comma-separated indices like "2,2,1,0" meaning: go to index 2 of root list,
// then index 2 of that item, then index 1, then index 0, and get the value.
func extractSMLValue(smlText string, indexPath string) string {
	msgs, errs := sml.ParseHSMSSlow(smlText)
	if len(errs) > 0 || len(msgs) == 0 {
		return ""
	}
	msg := msgs[0]

	indices := strings.Split(indexPath, ",")
	indexPathInts := make([]int, 0, len(indices))
	for _, idx := range indices {
		idx = strings.TrimSpace(idx)
		if idx == "" {
			continue
		}
		n, err := strconv.Atoi(idx)
		if err != nil {
			return ""
		}
		indexPathInts = append(indexPathInts, n)
	}

	// Navigate to the deepest parent, then get the final leaf
	root := msg.Item()
	if len(indexPathInts) == 0 {
		return formatItemValue(root)
	}

	// Use Get to navigate to the target
	parentIndices := indexPathInts[:len(indexPathInts)-1]
	lastIdx := indexPathInts[len(indexPathInts)-1]

	var target secs2.Item
	if len(parentIndices) == 0 {
		target = root
	} else {
		var err error
		target, err = root.Get(parentIndices...)
		if err != nil {
			return ""
		}
	}

	// Get the item at lastIdx from the list
	items, err := target.ToList()
	if err != nil || lastIdx >= len(items) {
		return ""
	}

	return formatItemValue(items[lastIdx])
}

func formatItemValue(item secs2.Item) string {
	val := item.ToSML()
	// Remove type prefix like <U4[1] or <A[1] from ToSML output, and trailing >
	re := regexp.MustCompile(`^<[A-Z]\d*(\[\d+\])?\s+`)
	val = re.ReplaceAllString(val, "")
	val = strings.TrimSuffix(val, ">")
	// Remove surrounding quotes from string values
	val = strings.TrimPrefix(val, `"`)
	val = strings.TrimSuffix(val, `"`)
	return strings.TrimSpace(val)
}
