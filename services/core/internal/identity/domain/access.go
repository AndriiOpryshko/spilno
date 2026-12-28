package domain

// PathKind says which grant a request asks for.
type PathKind int

const (
	AssociationPath PathKind = iota
	OperatorPath
)

// Actor is the signed-in person as the identity middleware knows them.
type Actor struct {
	AccountID      string
	Email          string
	AssociationID  string
	Member         bool   // a current roster entry in AssociationID
	Position       string // of that entry: head, member or auditor
	Admin          bool   // the installation's admin, and AssociationID is the installation's association
	ReadOnly       bool   // AssociationID is disabled
	DisabledReason string // the reason shown when ReadOnly refuses
	Operator       bool
}

// Decision is the verdict for one request.
type Decision struct {
	Allowed bool
	Code    string
	Reason  string
}

// PositionAuditor is the ревізор: on the roster, not on the board.
const PositionAuditor = "auditor"

// Decide is the pure access decision per request. write says the request's method may change something.
func Decide(a Actor, path PathKind, operationID string, write bool) Decision {
	if path == OperatorPath {
		if a.Operator {
			return Decision{Allowed: true}
		}
		return Decision{Code: CodeNotOperator}
	}
	if !a.Member && !a.Admin {
		return Decision{Code: CodeNotCurrentMember}
	}
	// previewSample is a POST that writes nothing, so whoever reads may run it.
	write = write && operationID != "previewSample"
	// startStorageConnection is a GET that starts a write.
	board := a.Member && a.Position != PositionAuditor
	if !board && (write || operationID == "startStorageConnection") {
		switch {
		case a.Admin && (operationID == "createBoardMember" || operationID == "updateBoardMember" ||
			operationID == "startStorageConnection" || operationID == "completeStorageConnection" ||
			operationID == "startStorageMove" || operationID == "cancelStorageMove" || operationID == "completeStorageMove" ||
			operationID == "saveAssociationSettings" || operationID == "updateAssociation" ||
			operationID == "updateAssociationRequisites" || operationID == "updateAssociationFund"):
		default:
			return Decision{Code: CodeBoardOnly}
		}
	}
	if a.ReadOnly {
		switch operationID {
		case "searchRegistry", "getSignedProtocol", "downloadFile":
		default:
			return Decision{Code: CodeAssociationDisabled, Reason: a.DisabledReason}
		}
	}
	return Decision{Allowed: true}
}
