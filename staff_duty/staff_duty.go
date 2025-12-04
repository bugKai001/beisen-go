package staff_duty

import (
	"fmt"

	"github.com/bugKai001/beison-go/context"
	"github.com/bugKai001/beison-go/util"
)

const (
	// QueryStaffDutyByTimeWindow 根据时间窗滚动查询变动的员工与单条任职信
	QueryStaffDutyByTimeWindow = "https://openapi.italent.cn/TenantBaseExternal/api/v5/Employee/GetByTimeWindow"
)

// StaffDuty 员工任职
type StaffDuty struct {
	*context.Context
}

// NewStaffDuty new StaffDuty
func NewStaffDuty(ctx *context.Context) *StaffDuty {
	return &StaffDuty{ctx}
}

type StaffQueryRequest struct {
	EmpStatus           []int          `json:"empStatus,omitempty"`           // 员工状态列表
	EmployType          []int          `json:"employType,omitempty"`          // 雇佣类型列表
	ServiceType         []int          `json:"serviceType,omitempty"`         // 服务类型列表
	ApprovalStatuses    []int          `json:"approvalStatuses,omitempty"`    // 审批状态列表
	TimeWindowQueryType int            `json:"timeWindowQueryType,omitempty"` // 时间窗查询类型
	StartTime           string         `json:"startTime,omitempty"`           // 时间范围开始时间
	StopTime            string         `json:"stopTime,omitempty"`            // 时间范围结束时间
	Capacity            int            `json:"capacity,omitempty"`            // 每批次数目
	Columns             []string       `json:"columns,omitempty"`             // 查询列
	ExtQueries          []ExtQuery     `json:"extQueries,omitempty"`          // 自定义字段查询条件
	IsWithDeleted       bool           `json:"isWithDeleted,omitempty"`       // 是否包含已删除数据
	EnableTranslate     bool           `json:"enableTranslate,omitempty"`     // 开启数据源自动翻译功能
	Sort                map[string]int `json:"sort,omitempty"`                // 排序规则
	ScrollId            string         `json:"scrollId,omitempty"`            // 本批次的ScrollId
}

type ExtQuery struct {
	FieldName         string   `json:"fieldName"`                   // 字段名
	QueryType         int      `json:"queryType"`                   // 查询类型（5:等于,6:不等于,7:区间）
	Values            []string `json:"values"`                      // 查询值
	IncludeLowerValue bool     `json:"includeLowerValue,omitempty"` // 包含最小值（仅区间查询有效）
	IncludeUpperValue bool     `json:"includeUpperValue,omitempty"` // 包含最大值（仅区间查询有效）
}

type StaffQueryResponse struct {
	util.CommonError
	ScrollId   string  `json:"scrollId"`   // 下批次滚动ID（scrollId）
	IsLastData bool    `json:"isLastData"` // 是否最后一批次数据：true表明后面没数据了，false表示后面还有数据
	Total      int     `json:"total"`      // 数据总数
	Data       []Staff `json:"data"`       // 本批次数据结果
}

// Staff 员工信息
type Staff struct {
	OriginalId   string      `json:"originalId"`   // 原始ID
	EmployeeInfo StaffInfo   `json:"employeeInfo"` // 员工基本信息
	RecordInfo   StaffRecord `json:"recordInfo"`   // 员工记录信息
}

// StaffInfo 员工基本信息
type StaffInfo struct {
	UserID                       int               `json:"userID"`                       // 用户ID
	Name                         string            `json:"name"`                         // 姓名
	Name2                        string            `json:"_Name"`                        // 姓名（内部字段）
	Gender                       string            `json:"gender"`                       // 性别
	Email                        string            `json:"email"`                        // 邮箱
	IDType                       string            `json:"iDType"`                       // 证件类型
	IDNumber                     string            `json:"iDNumber"`                     // 证件号码
	Birthday                     string            `json:"birthday"`                     // 生日
	WorkDate                     string            `json:"workDate"`                     // 工作日期
	HomeAddress                  string            `json:"homeAddress"`                  // 家庭地址
	MobilePhone                  string            `json:"mobilePhone"`                  // 手机号
	WeiXin                       string            `json:"weiXin"`                       // 微信
	IDPhoto                      string            `json:"iDPhoto"`                      // 证件照片
	PersonalHomepage             string            `json:"personalHomepage"`             // 个人主页
	Speciality                   string            `json:"speciality"`                   // 特长
	Major                        string            `json:"major"`                        // 专业
	PostalCode                   string            `json:"postalCode"`                   // 邮政编码
	PassportNumber               string            `json:"passportNumber"`               // 护照号码
	Constellation                string            `json:"constellation"`                // 星座
	BloodType                    string            `json:"bloodType"`                    // 血型
	ResidenceAddress             string            `json:"residenceAddress"`             // 居住地址
	JoinPartyDate                string            `json:"joinPartyDate"`                // 入党日期
	DomicileType                 string            `json:"domicileType"`                 // 户籍类型
	EmergencyContact             string            `json:"emergencyContact"`             // 紧急联系人
	EmergencyContactRelationship string            `json:"emergencyContactRelationship"` // 紧急联系人关系
	EmergencyContactPhone        string            `json:"emergencyContactPhone"`        // 紧急联系人电话
	QQ                           string            `json:"qQ"`                           // QQ号
	AboutMe                      string            `json:"aboutMe"`                      // 关于我
	HomePhone                    string            `json:"homePhone"`                    // 家庭电话
	GraduateDate                 string            `json:"graduateDate"`                 // 毕业日期
	MarryCategory                string            `json:"marryCategory"`                // 婚姻状况
	PoliticalStatus              string            `json:"politicalStatus"`              // 政治面貌
	Nationality                  int               `json:"nationality"`                  // 国籍
	Nation                       string            `json:"nation"`                       // 民族
	Birthplace                   string            `json:"birthplace"`                   // 出生地
	RegistAddress                string            `json:"registAddress"`                // 注册地址
	EducationLevel               string            `json:"educationLevel"`               // 教育程度
	LastSchool                   string            `json:"lastSchool"`                   // 最后毕业学校
	EngName                      string            `json:"engName"`                      // 英文名
	OfficeTel                    string            `json:"officeTel"`                    // 办公电话
	BusinessAddress              string            `json:"businessAddress"`              // 办公地址
	BackupMail                   string            `json:"backupMail"`                   // 备用邮箱
	ApplicantId                  string            `json:"applicantId"`                  // 申请者ID
	Age                          string            `json:"age"`                          // 年龄
	BusinessModifiedBy           int               `json:"businessModifiedBy"`           // 业务修改人
	BusinessModifiedTime         string            `json:"businessModifiedTime"`         // 业务修改时间
	SourceType                   int               `json:"sourceType"`                   // 来源类型
	ObjectId                     string            `json:"objectId"`                     // 对象ID
	CustomProperties             interface{}       `json:"customProperties"`             // 自定义属性
	TranslateProperties          map[string]string `json:"translateProperties"`          // 翻译属性
	CreatedBy                    int               `json:"createdBy"`                    // 创建人
	CreatedTime                  string            `json:"createdTime"`                  // 创建时间
	ModifiedBy                   int               `json:"modifiedBy"`                   // 修改人
	ModifiedTime                 string            `json:"modifiedTime"`                 // 修改时间
	StdIsDeleted                 bool              `json:"stdIsDeleted"`                 // 标准是否删除
}

// StaffRecord 员工记录信息
type StaffRecord struct {
	UserID                  int               `json:"userID"`                  // 用户ID
	PObjectDataID           string            `json:"pObjectDataID"`           // 父对象数据ID
	OIdDepartment           int               `json:"oIdDepartment"`           // 部门ID
	StartDate               string            `json:"startDate"`               // 开始日期
	StopDate                string            `json:"stopDate"`                // 结束日期
	JobNumber               string            `json:"jobNumber"`               // 工号
	EntryDate               string            `json:"entryDate"`               // 入职日期
	LastWorkDate            string            `json:"lastWorkDate"`            // 最后工作日
	RegularizationDate      string            `json:"regularizationDate"`      // 转正日期
	Probation               string            `json:"probation"`               // 试用期
	Order                   string            `json:"order"`                   // 排序
	EmployType              int               `json:"employType"`              // 雇佣类型
	ServiceType             int               `json:"serviceType"`             // 服务类型
	ServiceStatus           int               `json:"serviceStatus"`           // 服务状态
	ApprovalStatus          int               `json:"approvalStatus"`          // 审批状态
	EmploymentSource        string            `json:"employmentSource"`        // 雇佣来源
	EmploymentForm          string            `json:"employmentForm"`          // 雇佣形式
	IsCharge                string            `json:"isCharge"`                // 是否负责人
	OIdJobPost              string            `json:"oIdJobPost"`              // 岗位ID
	OIdJobSequence          string            `json:"oIdJobSequence"`          // 职务序列ID
	OIdProfessionalLine     string            `json:"oIdProfessionalLine"`     // 专业线ID
	OIdJobPosition          string            `json:"oIdJobPosition"`          // 职位ID
	OIdJobLevel             string            `json:"oIdJobLevel"`             // 职级ID
	OidJobGrade             string            `json:"oidJobGrade"`             // 职等ID
	Place                   string            `json:"place"`                   // 地点
	EmployeeStatus          string            `json:"employeeStatus"`          // 员工状态
	EmploymentType          string            `json:"employmentType"`          // 雇佣类型
	EmploymentChangeID      string            `json:"employmentChangeID"`      // 雇佣变更ID
	ChangedStatus           string            `json:"changedStatus"`           // 变更状态
	POIdEmpAdmin            int               `json:"pOIdEmpAdmin"`            // 管理员ID
	POIdEmpReserve2         string            `json:"pOIdEmpReserve2"`         // 备用字段2
	BusinessTypeOID         string            `json:"businessTypeOID"`         // 业务类型OID
	ChangeTypeOID           string            `json:"changeTypeOID"`           // 变更类型OID
	EntryStatus             string            `json:"entryStatus"`             // 入职状态
	IsCurrentRecord         bool              `json:"isCurrentRecord"`         // 是否当前记录
	WorkYearBefore          string            `json:"workYearBefore"`          // 之前工作年限
	WorkYearGroupBefore     string            `json:"workYearGroupBefore"`     // 之前集团工作年限
	WorkYearCompanyBefore   int               `json:"workYearCompanyBefore"`   // 之前公司工作年限
	WorkYearTotal           string            `json:"workYearTotal"`           // 总工作年限
	WorkYearGroupTotal      string            `json:"workYearGroupTotal"`      // 集团总工作年限
	WorkYearCompanyTotal    int               `json:"workYearCompanyTotal"`    // 公司总工作年限
	OIdOrganization         int               `json:"oIdOrganization"`         // 组织ID
	Whereabouts             string            `json:"whereabouts"`             // 去向
	BlackStaffDesc          string            `json:"blackStaffDesc"`          // 黑名单员工描述
	BlackListAddReason      string            `json:"blackListAddReason"`      // 加入黑名单原因
	TransitionTypeOID       string            `json:"transitionTypeOID"`       // 调动类型OID
	ChangeReason            string            `json:"changeReason"`            // 变更原因
	ProbationResult         string            `json:"probationResult"`         // 试用期结果
	ProbationActualStopDate string            `json:"probationActualStopDate"` // 试用期实际结束日期
	ProbationStartDate      string            `json:"probationStartDate"`      // 试用期开始日期
	ProbationStopDate       string            `json:"probationStopDate"`       // 试用期结束日期
	IsHaveProbation         string            `json:"isHaveProbation"`         // 是否有试用期
	Remarks                 string            `json:"remarks"`                 // 备注
	AddOrNotBlackList       string            `json:"addOrNotBlackList"`       // 是否加入黑名单
	BusinessModifiedBy      int               `json:"businessModifiedBy"`      // 业务修改人
	BusinessModifiedTime    string            `json:"businessModifiedTime"`    // 业务修改时间
	TraineeStartDate        string            `json:"traineeStartDate"`        // 实习生开始日期
	ObjectId                string            `json:"objectId"`                // 对象ID
	CustomProperties        interface{}       `json:"customProperties"`        // 自定义属性
	TranslateProperties     map[string]string `json:"translateProperties"`     // 翻译属性
	CreatedBy               int               `json:"createdBy"`               // 创建人
	CreatedTime             string            `json:"createdTime"`             // 创建时间
	ModifiedBy              int               `json:"modifiedBy"`              // 修改人
	ModifiedTime            string            `json:"modifiedTime"`            // 修改时间
	StdIsDeleted            bool              `json:"stdIsDeleted"`            // 标准是否删除
}

// QueryStaffDutyByTimeWindow 根据时间窗滚动查询变动的员工与单条任职信息
func (staffDuty *StaffDuty) QueryStaffDutyByTimeWindow(in StaffQueryRequest) (res StaffQueryResponse, err error) {
	token, err := staffDuty.GetAccessToken()
	if err != nil {
		return
	}
	response, err := util.PostJSON(QueryStaffDutyByTimeWindow, token, in)
	fmt.Println("response", string(response))
	// 使用通用方法返回错误
	err = util.DecodeWithError(response, &res, "QueryStaffDutyByTimeWindow")
	return
}
