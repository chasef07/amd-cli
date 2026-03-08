package domain

type RoutingRule string

const (
	RoutingNotAccepted RoutingRule = "not_accepted"
	RoutingBachOnly    RoutingRule = "bach_only"
	RoutingBachLicht   RoutingRule = "bach_licht"
	RoutingAll         RoutingRule = "all_three"
)

type InsuranceEntry struct {
	CarrierID string
	Routing   RoutingRule
}

var InsuranceNameMap = map[string]InsuranceEntry{
	// iCare Network — car40907
	"aetna better health":            {CarrierID: "car40907", Routing: RoutingAll},
	"aetna better health of florida": {CarrierID: "car40907", Routing: RoutingAll},
	"aetna healthy kids":             {CarrierID: "car40907", Routing: RoutingAll},
	"aetna medicare hmo":             {CarrierID: "car40907", Routing: RoutingAll},
	"community care plan":            {CarrierID: "car40907", Routing: RoutingAll},
	"florida community care":         {CarrierID: "car40907", Routing: RoutingAll},
	"florida complete care":          {CarrierID: "car40907", Routing: RoutingAll},
	"miami childrens health plan":    {CarrierID: "car40907", Routing: RoutingAll},
	"simply medicaid":                {CarrierID: "car40907", Routing: RoutingAll},
	"vivida":                         {CarrierID: "car40907", Routing: RoutingAll},
	"doctors health medicare":        {CarrierID: "car40907", Routing: RoutingNotAccepted},

	// United Healthcare — car40923
	"united healthcare":                     {CarrierID: "car40923", Routing: RoutingAll},
	"united healthcare aarp medicare":       {CarrierID: "car40923", Routing: RoutingAll},
	"united healthcare all savers":          {CarrierID: "car40923", Routing: RoutingAll},
	"united healthcare golden rule":         {CarrierID: "car40923", Routing: RoutingAll},
	"united healthcare nhp":                 {CarrierID: "car40923", Routing: RoutingAll},
	"united healthcare shared services":     {CarrierID: "car40923", Routing: RoutingAll},
	"united healthcare student resources":   {CarrierID: "car40923", Routing: RoutingAll},
	"united healthcare surest":              {CarrierID: "car40923", Routing: RoutingAll},
	"umr":                                   {CarrierID: "car40923", Routing: RoutingAll},
	"united healthcare individual exchange": {CarrierID: "car40923", Routing: RoutingBachLicht},
	"preferred care partners":               {CarrierID: "car40923", Routing: RoutingNotAccepted},

	// Envolve Network — car281245
	"ambetter":                   {CarrierID: "car281245", Routing: RoutingAll},
	"ambetter select":            {CarrierID: "car281245", Routing: RoutingAll},
	"ambetter value":             {CarrierID: "car281245", Routing: RoutingAll},
	"childrens medical services": {CarrierID: "car281245", Routing: RoutingAll},
	"envolve vision":             {CarrierID: "car281245", Routing: RoutingAll},
	"staywell medicare":          {CarrierID: "car281245", Routing: RoutingAll},
	"sunshine medicaid":          {CarrierID: "car281245", Routing: RoutingAll},
	"wellcare":                   {CarrierID: "car281245", Routing: RoutingAll},

	// Humana Consolidated — car308175
	"humana gold":              {CarrierID: "car308175", Routing: RoutingBachOnly},
	"humana medicaid":          {CarrierID: "car308175", Routing: RoutingBachOnly},
	"humana medicare":          {CarrierID: "car308175", Routing: RoutingBachOnly},
	"humana ppo":               {CarrierID: "car308175", Routing: RoutingBachOnly},
	"humana premier hmo":       {CarrierID: "car308175", Routing: RoutingBachOnly},
	"molina medicare":          {CarrierID: "car308175", Routing: RoutingBachOnly},
	"cigna medicare advantage": {CarrierID: "car308175", Routing: RoutingBachLicht},
	"molina marketplace":       {CarrierID: "car308175", Routing: RoutingNotAccepted},

	// Florida Blue — car40897
	"florida blue":                      {CarrierID: "car40897", Routing: RoutingAll},
	"florida blue medicare ppo":         {CarrierID: "car40897", Routing: RoutingAll},
	"florida blue ppo federal employee": {CarrierID: "car40897", Routing: RoutingAll},
	"florida blue ppo out of state":     {CarrierID: "car40897", Routing: RoutingAll},
	"florida blue steward tier 1":       {CarrierID: "car40897", Routing: RoutingBachOnly},
	"florida blueselect":                {CarrierID: "car40897", Routing: RoutingNotAccepted},

	// Cigna — car301345
	"cigna hmo":                       {CarrierID: "car301345", Routing: RoutingAll},
	"cigna miami dade public schools": {CarrierID: "car301345", Routing: RoutingAll},
	"cigna open access":               {CarrierID: "car301345", Routing: RoutingAll},
	"cigna ppo":                       {CarrierID: "car301345", Routing: RoutingAll},
	"cigna local plus":                {CarrierID: "car301345", Routing: RoutingBachOnly},

	// Aetna — car40887
	"aetna":                         {CarrierID: "car40887", Routing: RoutingAll},
	"aetna qhp individual exchange": {CarrierID: "car40887", Routing: RoutingAll},
	"aetna epo north broward":       {CarrierID: "car40887", Routing: RoutingBachOnly},
	"aetna epo university of miami": {CarrierID: "car40887", Routing: RoutingNotAccepted},

	// Tricare — car40921
	"tricare prime":    {CarrierID: "car40921", Routing: RoutingBachLicht},
	"tricare select":   {CarrierID: "car40921", Routing: RoutingBachLicht},
	"tricare for life": {CarrierID: "car40921", Routing: RoutingBachLicht},

	// Standalone Carriers
	"avmed medicare advantage": {CarrierID: "car301737", Routing: RoutingNotAccepted},
	"florida blue hmo":         {CarrierID: "car280750", Routing: RoutingNotAccepted},
	"eye america aao":          {CarrierID: "car308627", Routing: RoutingBachOnly},
	"meritain health":          {CarrierID: "car301578", Routing: RoutingBachOnly},
	"avmed":                    {CarrierID: "car40890", Routing: RoutingBachLicht},
	"oscar health":             {CarrierID: "car284233", Routing: RoutingBachLicht},
	"florida medicaid":         {CarrierID: "car40899", Routing: RoutingAll},
	"florida medicare":         {CarrierID: "car40900", Routing: RoutingAll},
	"imagine health":           {CarrierID: "car308142", Routing: RoutingAll},
	"medicaid":                 {CarrierID: "car303033", Routing: RoutingAll},
	"molina medicaid":          {CarrierID: "car40912", Routing: RoutingAll},
	"multiplan phcs":           {CarrierID: "car301648", Routing: RoutingAll},
	"sunhealth":                {CarrierID: "car308086", Routing: RoutingAll},
	"united healthcare global": {CarrierID: "car284971", Routing: RoutingAll},
}

var CarrierRoutingMap = map[string]RoutingRule{
	"car281648": RoutingNotAccepted,
	"car40916":  RoutingNotAccepted,
	"car301737": RoutingNotAccepted,
	"car280750": RoutingNotAccepted,
	"car303033": RoutingBachOnly,
	"car40906":  RoutingBachOnly,
	"car303062": RoutingBachOnly,
	"car303061": RoutingBachOnly,
	"car308175": RoutingBachOnly,
	"car308627": RoutingBachOnly,
	"car301578": RoutingBachOnly,
	"car40890":  RoutingBachLicht,
	"car302890": RoutingBachLicht,
	"car284233": RoutingBachLicht,
	"car284327": RoutingBachLicht,
	"car40921":  RoutingBachLicht,
	"car40922":  RoutingBachLicht,
}

var AmbiguousCarriers = map[string]bool{
	"car40887":  true,
	"car40897":  true,
	"car40912":  true,
	"car40923":  true,
	"car301345": true,
}

func ColumnsForRouting(rule RoutingRule) map[string]bool {
	switch rule {
	case RoutingNotAccepted:
		return nil
	case RoutingBachOnly:
		return map[string]bool{"1716": true}
	case RoutingBachLicht:
		return map[string]bool{"1716": true, "1723": true}
	default:
		return map[string]bool{"1716": true, "1723": true, "1726": true}
	}
}

func ProvidersForRouting(rule RoutingRule) []string {
	switch rule {
	case RoutingNotAccepted:
		return nil
	case RoutingBachOnly:
		return []string{"Dr. Bach"}
	case RoutingBachLicht:
		return []string{"Dr. Bach", "Dr. Licht"}
	default:
		return []string{"Dr. Bach", "Dr. Licht", "Dr. Noel"}
	}
}

var InsuranceAliases = map[string]string{
	"oscar":             "oscar health",
	"humana":            "humana ppo",
	"tricare":           "tricare select",
	"united":            "united healthcare",
	"uhc":               "united healthcare",
	"cigna":             "cigna ppo",
	"blue cross":        "florida blue",
	"bcbs":              "florida blue",
	"medicare":          "florida medicare",
	"sunshine":          "sunshine medicaid",
	"sunshine health":   "sunshine medicaid",
	"staywell":          "staywell medicare",
	"simply":            "simply medicaid",
	"simply healthcare": "simply medicaid",
	"multiplan":         "multiplan phcs",
	"phcs":              "multiplan phcs",
	"imagine":           "imagine health",
	"envolve":           "envolve vision",
	"meritain":          "meritain health",
	"eye america":       "eye america aao",
	"preferred care":    "preferred care partners",
	"community care":    "community care plan",
	"doctors health":    "doctors health medicare",
	"miami childrens":   "miami childrens health plan",
	"childrens medical": "childrens medical services",
	"sun health":        "sunhealth",
}

func LookupInsurance(name string) (InsuranceEntry, bool) {
	normalized := NormalizeForLookup(name)

	if entry, ok := InsuranceNameMap[normalized]; ok {
		return entry, ok
	}

	if canonical, ok := InsuranceAliases[normalized]; ok {
		entry, ok := InsuranceNameMap[canonical]
		return entry, ok
	}

	return InsuranceEntry{}, false
}

func RoutingForCarrierID(carrierID string) (RoutingRule, bool) {
	ambiguous := AmbiguousCarriers[carrierID]

	if rule, ok := CarrierRoutingMap[carrierID]; ok {
		return rule, ambiguous
	}

	return RoutingAll, ambiguous
}

func ParseRoutingRule(s string) RoutingRule {
	switch RoutingRule(s) {
	case RoutingNotAccepted:
		return RoutingNotAccepted
	case RoutingBachOnly:
		return RoutingBachOnly
	case RoutingBachLicht:
		return RoutingBachLicht
	case RoutingAll:
		return RoutingAll
	default:
		return RoutingAll
	}
}
