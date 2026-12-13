// Package contract는 객체 사이의 모든 관계다. 인터페이스만 있다.
// 어떤 객체도 다른 객체의 구체 타입을 모른다 — 여기 있는 이름으로만 서로를 안다.
// 인터페이스마다 메서드는 다섯 개 이하다 (archtest가 강제한다).
package contract

import (
	"context"
	"io"
	"time"

	"github.com/KangminNa/naru/internal/model"
)

// ── A. 관리자로 들어오기 ─────────────────────

// PasswordHasher는 비밀번호를 해시하고, 맞는지 본다.
type PasswordHasher interface {
	Hash(password string) (model.PasswordHash, error)
	Matches(password string, h model.PasswordHash) bool
}

// LoginLimiter는 같은 IP에서 계속 틀리면 잠근다.
type LoginLimiter interface {
	Allowed(ip string) bool
	Failed(ip string)
	Succeeded(ip string)
}

// SetupKey는 첫 설정 열쇠를 만들고, 계정이 없을 때만 맞는지 본다.
type SetupKey interface {
	Value() string
	Matches(ctx context.Context, key string) bool
}

// LoginManager는 로그인·로그아웃하고, 세션의 주인이 누구인지 알려준다.
type LoginManager interface {
	LogIn(ctx context.Context, ip, user, password string) (model.SessionToken, error)
	WhoIs(ctx context.Context, t model.SessionToken) (model.Account, bool)
	LogOut(ctx context.Context, t model.SessionToken)
}

// AccountManager는 첫 계정을 만들고, 비밀번호를 바꾸고, 셸에서 되찾거나 초기화한다.
type AccountManager interface {
	CreateFirst(ctx context.Context, setupKey string, user model.Username, password string) (model.SessionToken, error)
	ChangePassword(ctx context.Context, who model.Account, current, next string, keep model.SessionToken) error
	Recover(ctx context.Context, user, password string) error
	ResetAll(ctx context.Context) error
	Names(ctx context.Context) ([]string, error)
}

// AccountReader는 계정을 읽는다.
type AccountReader interface {
	Count(ctx context.Context) (int, error)
	FindByName(ctx context.Context, user string) (model.Account, model.PasswordHash, error)
	Names(ctx context.Context) ([]string, error)
}

// AccountStore는 계정을 저장한다.
type AccountStore interface {
	CreateFirst(ctx context.Context, u model.Username, h model.PasswordHash) (model.AccountID, error)
	SetPassword(ctx context.Context, id model.AccountID, h model.PasswordHash) error
	DeleteAll(ctx context.Context) error
}

// SessionStore는 로그인 세션을 저장하고 찾는다.
type SessionStore interface {
	Save(ctx context.Context, d model.SessionDigest, who model.AccountID, until time.Time) error
	FindOwner(ctx context.Context, d model.SessionDigest, now time.Time) (model.Account, bool)
	Delete(ctx context.Context, d model.SessionDigest) error
	DeleteOthers(ctx context.Context, who model.AccountID, keep model.SessionDigest) error
}

// ── B. 서버 설정 정하기 ──────────────────────

// AdminDomainSetting은 관리 주소를 정하고 알려준다. 환경 변수가 화면보다 우선한다.
type AdminDomainSetting interface {
	Get(ctx context.Context) (model.DomainName, model.SetBy)
	Set(ctx context.Context, d model.DomainName) error // 빈 값이면 지운다
}

// CertEmailSetting은 인증서 연락처 이메일을 정하고 알려준다.
type CertEmailSetting interface {
	Get(ctx context.Context) (model.Email, model.SetBy)
	Set(ctx context.Context, e model.Email) error
}

// SetupProgress는 첫 설정을 마쳤는지 기록하고 알려준다.
type SetupProgress interface {
	Done(ctx context.Context) bool
	MarkDone(ctx context.Context) error
}

// SettingStore는 서버 설정 값을 저장한다.
type SettingStore interface {
	Get(ctx context.Context, key string) (string, bool)
	Set(ctx context.Context, key, value string) error
	Delete(ctx context.Context, key string) error
}

// ── C. 서비스 관리하기 ───────────────────────

// ServiceEditor는 서비스를 만들고·고치고, 주소를 붙이고 뗀다.
type ServiceEditor interface {
	Create(ctx context.Context, in model.ServiceInput) (model.ServiceID, error)
	Update(ctx context.Context, id model.ServiceID, in model.ServiceInput) (needsRedeploy bool, err error)
	AddDomain(ctx context.Context, id model.ServiceID, d model.DomainInput) error
	RemoveDomain(ctx context.Context, id model.ServiceID, d model.DomainID) error
	SetPort(ctx context.Context, id model.ServiceID, p model.Port) error // 앱 포트만 바꾼다 — 다시 배포하지 않고 웹서버만 따라간다
}

// TargetEditor는 주소가 가리킬 대상(Compose의 서비스·포트)을 바꾼다. 다시 배포하지 않고 웹서버만 따라간다.
type TargetEditor interface {
	SetTarget(ctx context.Context, id model.ServiceID, d model.DomainID, t model.DomainTarget) error
}

// ServiceLauncher는 서비스를 만들고 첫 배포까지 한 번에 한다.
type ServiceLauncher interface {
	Launch(ctx context.Context, in model.ServiceInput) (model.ServiceID, model.DeploymentID, error)
}

// NameChooser는 이름을 비워 두면 지어 주고, 겹치는지 본다.
type NameChooser interface {
	Choose(ctx context.Context, in model.ServiceInput) (model.ServiceName, error)
}

// DomainChecker는 주소가 다른 서비스나 관리 화면과 겹치는지 본다.
type DomainChecker interface {
	Check(ctx context.Context, d model.DomainName) error
}

// ServiceReader는 서비스를 (주소와 함께) 읽는다.
type ServiceReader interface {
	List(ctx context.Context) ([]model.Service, error)
	Get(ctx context.Context, id model.ServiceID) (model.Service, error)
	NameTaken(ctx context.Context, n model.ServiceName) bool
}

// ServiceStore는 서비스를 저장한다.
type ServiceStore interface {
	Create(ctx context.Context, s model.NewService) (model.ServiceID, error)
	Update(ctx context.Context, id model.ServiceID, s model.ServiceSettings) error
	Delete(ctx context.Context, id model.ServiceID) error
}

// DomainStore는 서비스에 붙은 주소를 저장한다.
type DomainStore interface {
	FindOwner(ctx context.Context, d model.DomainName) (model.ServiceID, bool)
	Add(ctx context.Context, id model.ServiceID, d model.DomainInput) error
	Remove(ctx context.Context, id model.ServiceID, d model.DomainID) error
	SetTarget(ctx context.Context, id model.ServiceID, d model.DomainID, t model.DomainTarget) error
}

// SecretStore는 서비스의 비밀을 저장한다.
type SecretStore interface {
	Get(ctx context.Context, id model.ServiceID) (model.ServiceSecrets, error)
	Set(ctx context.Context, id model.ServiceID, s model.ServiceSecrets) error
}

// LiveStateStore는 지금 도는 것을 저장한다.
type LiveStateStore interface {
	Save(ctx context.Context, id model.ServiceID, s model.LiveState) error
}

// ── D. 종류마다 다르게 다루기 ─────────────────

// InputChecker는 이 종류에 필요한 값이 다 있는지 보고, 이 종류에 맞게 정리한다 (안 쓰는 칸 비우기, 기본 브랜치).
type InputChecker interface {
	Check(in model.ServiceInput) (model.ServiceInput, error)
}

// VersionBuilder는 새 버전을 만든다.
type VersionBuilder interface {
	Build(ctx context.Context, req model.BuildRequest, log DeployLogWriter) (model.Version, error)
}

// VersionSwapper는 새 버전으로 바꿔 끼운다. Swap은 새 것을 띄우고 응답까지만 확인한다 — 실패하면 지금 도는 것을 그대로 둔다.
// Retire는 웹서버를 맞춘 뒤에 옛 것을 내린다 (맞추기가 실패하면 둘 다 남긴다).
type VersionSwapper interface {
	Swap(ctx context.Context, req model.SwapRequest, v model.Version, log DeployLogWriter) (model.LiveState, error)
	Retire(ctx context.Context, s model.Service, keep model.LiveState, log DeployLogWriter)
}

// DestinationFinder는 웹서버가 요청을 보낼 곳을 알려준다.
type DestinationFinder interface {
	Find(s model.Service) model.Destination                      // 서비스의 앱 — 경로별 연결도 이것을 쓴다
	ForDomain(s model.Service, d model.Domain) model.Destination // 그 주소가 가리키는 곳 — 앱이 하나인 종류는 Find와 같다
}

// StatusReader는 화면에 보일 상태를 읽는다.
type StatusReader interface {
	Read(s model.Service, containers model.ContainerStates) model.ServiceStatus
}

// KindTools는 종류 하나의 도구 묶음이다. 배포가 없는 종류는 Builder·Swapper가 nil.
type KindTools struct {
	Input       InputChecker
	Builder     VersionBuilder
	Swapper     VersionSwapper
	Destination DestinationFinder
	Status      StatusReader
	Runtime     ServiceRuntime // 여러 컨테이너로 도는 종류(Compose)만 — 비면 컨테이너 하나로 멈추고·켜고·지운다
}

// ServiceRuntime은 여러 컨테이너로 도는 서비스를 통째로 멈추고·켜고·지운다.
type ServiceRuntime interface {
	TurnOff(ctx context.Context, s model.Service) error
	TurnOn(ctx context.Context, s model.Service) error
	Remove(ctx context.Context, s model.Service) error // 컨테이너·네트워크·작업 폴더 — 데이터 볼륨은 남긴다
}

// KindLookup은 종류 이름으로 그 종류의 도구 묶음을 찾아 준다.
type KindLookup interface {
	Find(k model.KindName) (KindTools, bool)
}

// ── E. 배포하기 ────────────────────────────

// Deployer는 배포를 정해진 순서로 하고, 예전 버전으로 되돌린다.
type Deployer interface {
	Deploy(ctx context.Context, id model.ServiceID, why model.DeployReason) (model.DeploymentID, error)
	RollBack(ctx context.Context, id model.ServiceID, to model.DeploymentID) (model.DeploymentID, error)
	IsDeploying(id model.ServiceID) bool
}

// DeployLock은 서비스마다 배포를 한 번에 하나만 하게 하고, 그 사이에 온 요청은 한 번으로 합친다.
type DeployLock interface {
	TryLock(id model.ServiceID, why model.DeployReason) (unlock func() (again model.DeployReason, ok bool), locked bool)
	IsLocked(id model.ServiceID) bool
}

// DeployLogWriter는 배포 기록을 쓴다. Step은 "▶ 한국어 / English" 한 줄이다.
type DeployLogWriter interface {
	io.Writer
	Step(ko, en string)
}

// DeployLog는 배포 기록을 쓰고 1초마다 저장한다.
type DeployLog interface {
	Open(d model.DeploymentID) (w DeployLogWriter, close func() (whole string))
}

// OldVersionCleaner는 되돌리기용으로 최근 버전만 남기고 오래된 것을 지운다.
type OldVersionCleaner interface {
	Clean(ctx context.Context, s model.Service, live model.DeploymentID)
}

// ServiceControl은 서비스를 멈추고, 켜고, (컨테이너·이미지·파일째) 지운다.
type ServiceControl interface {
	Stop(ctx context.Context, id model.ServiceID) error
	Start(ctx context.Context, id model.ServiceID) error
	Remove(ctx context.Context, id model.ServiceID) error
}

// DeployHistoryReader는 배포 기록을 읽는다.
type DeployHistoryReader interface {
	Get(ctx context.Context, d model.DeploymentID) (model.Deployment, error)
	Recent(ctx context.Context, id model.ServiceID, n int) ([]model.Deployment, error)
	Succeeded(ctx context.Context, id model.ServiceID) ([]model.DeploymentID, error)
}

// DeployHistoryStore는 배포 기록을 저장한다.
type DeployHistoryStore interface {
	Start(ctx context.Context, id model.ServiceID, why model.DeployReason) (model.DeploymentID, error)
	SaveLog(ctx context.Context, d model.DeploymentID, log string) error
	Finish(ctx context.Context, d model.Deployment) error
	CloseInterrupted(ctx context.Context, note string) (int, error)
}

// ── F. push 받아 배포하기 ─────────────────────

// HookReceiver는 웹훅을 확인하고 배포를 맡기거나 거절한다.
type HookReceiver interface {
	Receive(ctx context.Context, id model.ServiceID, r model.HookRequest) model.HookResult
}

// SignatureChecker는 웹훅이 진짜 보낸 곳에서 왔는지 본다. 자기 방식이 아니면 CanCheck가 거짓 — 다음 것이 본다.
type SignatureChecker interface {
	CanCheck(r model.HookRequest) bool
	IsGenuine(r model.HookRequest, secret string) bool
}

// BranchFilter는 등록한 브랜치의 push인지 본다.
type BranchFilter interface {
	Wanted(r model.HookRequest, s model.Service) (ok bool, why string)
}

// HookLogStore는 웹훅을 받은 기록을 저장한다.
type HookLogStore interface {
	Save(ctx context.Context, id model.ServiceID, l model.HookLog) error
}

// ── G. 웹서버 맞추기 ─────────────────────────

// SiteMapBuilder는 서비스·관리 주소로 "주소마다 어디로 보낼지" 사이트 지도를 만든다.
type SiteMapBuilder interface {
	Build(ctx context.Context) (model.SiteMap, error)
}

// WebServerSync는 사이트 지도를 웹서버에 맞춘다.
type WebServerSync interface {
	SyncNow(ctx context.Context) error
	Status() model.WebServerStatus
}

// WebServerReach는 웹서버가 지도의 연결 대상 컨테이너에 닿게 한다.
// 다른 사용자 정의 네트워크의 컨테이너면 웹서버를 그 네트워크에 붙이고, 이 실행에서 붙였다가 필요 없어진 네트워크는 뗀다.
// 앱 네트워크에서는 떼지 않는다. 닿게 하지 못한 것은 돌려준다 — 그래도 설정 보내기는 막지 않는다.
type WebServerReach interface {
	Ensure(ctx context.Context, m model.SiteMap) []model.ReachProblem
}

// ConfigWriter는 사이트 지도를 웹서버 설정으로 쓴다.
type ConfigWriter interface {
	Write(m model.SiteMap) ([]byte, error)
}

// ConfigSender는 설정을 웹서버에 보낸다.
type ConfigSender interface {
	Send(ctx context.Context, config []byte) error
	Ping(ctx context.Context) error
}

// CertificateReader는 웹서버가 받아 둔 인증서를 읽는다. 공개 인증서만 열고 키 파일은 열지 않는다.
// 읽지 못하면 오류와 함께 빈 목록 — 쓰는 쪽은 "인증서 없음"으로 본다 (HTTP로라도 열리는 쪽으로 무너진다).
type CertificateReader interface {
	Read(ctx context.Context) (model.Certificates, error)
}

// ── I. 웹서버 설정 정하기 ─────────────────────

// WebSettingsEditor는 서비스의 웹서버 설정을 적용한다. 저장한 뒤 바로 웹서버에 맞춰 보고,
// 웹서버가 거절하면 저장을 되돌리고 model.RefusedError로 그 이유를 돌려준다.
// warnings는 적용은 됐지만 알려야 할 것 — 고급 칸에서 사이트 밖이라 버린 지시어 같은 것.
type WebSettingsEditor interface {
	Apply(ctx context.Context, id model.ServiceID, in model.WebSettingsInput) (warnings []string, err error)
}

// WebSettingsStore는 서비스의 웹서버 설정을 저장한다. 없으면 빈 설정이다.
type WebSettingsStore interface {
	Get(ctx context.Context, id model.ServiceID) (model.WebSettings, error)
	Set(ctx context.Context, id model.ServiceID, s model.WebSettings) error
}

// NginxTranslator는 nginx server 블록을 웹서버 설정 칸으로 옮긴다. 저장하지 않는다 — 화면이 미리 보여주고 사람이 적용한다.
type NginxTranslator interface {
	Translate(text string) model.NginxImport
}

// LoginHasher는 기본 인증 비밀번호를 웹서버가 아는 해시(bcrypt)로 만든다.
type LoginHasher interface {
	Hash(password string) (string, error)
}

// ── J. 지켜보기 ────────────────────────────

// HealthWatcher는 지켜보기가 마지막으로 본 것을 알려준다. 도는 고리(30초마다)는 만들 때 함께 돌려준다.
// 바뀔 때만 이벤트(ServiceDown·ServiceUp·WebServerDown …)를 낸다 — 보내는 일은 알리기가 듣고 한다.
type HealthWatcher interface {
	Snapshot() model.WatchSnapshot
}

// Diagnoser는 서비스 하나의 문제와 고칠 방법을 찾는다. 지켜보기 고리가 부르고, 결과는 Snapshot에 담긴다.
// 비싼 확인(다른 포트 찔러 보기, DNS 조회)은 여기에서만 한다 — 화면을 열 때는 하지 않는다.
type Diagnoser interface {
	Diagnose(ctx context.Context, s model.Service, states model.ContainerStates) []model.Finding
}

// ── K. 알리기 ─────────────────────────────

// AlertSettings는 알림 주소를 등록·삭제·시험하고, 보낸 결과를 보여준다. 화면에는 주소를 가린 모습만 준다.
type AlertSettings interface {
	Channels(ctx context.Context) ([]model.ChannelView, error)
	Add(ctx context.Context, in model.ChannelInput) error
	Remove(ctx context.Context, id model.ChannelID) error
	Test(ctx context.Context, id model.ChannelID) error
	Deliveries(ctx context.Context, n int) ([]model.Delivery, error)
}

// ChannelStore는 알림 주소를 저장한다. 주소와 시크릿은 비밀이다.
type ChannelStore interface {
	List(ctx context.Context) ([]model.AlertChannel, error)
	Add(ctx context.Context, c model.AlertChannel) (model.ChannelID, error)
	Remove(ctx context.Context, id model.ChannelID) error
}

// DeliveryLog는 보낸 결과를 남긴다 (최근 것만).
type DeliveryLog interface {
	Save(ctx context.Context, d model.Delivery) error
	Recent(ctx context.Context, n int) ([]model.Delivery, error)
}

// ── H. 보여주기 ────────────────────────────

// ServiceViewer는 화면에 보여줄 서비스 모습을 모은다. 비밀(토큰·비밀번호)은 담지 않는다.
type ServiceViewer interface {
	Home(ctx context.Context) (model.HomeView, error)
	Detail(ctx context.Context, id model.ServiceID) (model.ServiceView, error)
	Deployment(ctx context.Context, id model.ServiceID, d model.DeploymentID) (model.DeploymentView, error)
	Logs(ctx context.Context, id model.ServiceID, q model.LogQuery) (model.LogsView, error) // 앱 출력과 요청을 시간순으로 (지난 배포는 보관한 것에서)
}

// ContainerFinder는 Naru가 띄우지 않은, 이 서버의 다른 컨테이너를 찾는다. 보기만 한다 — 끄거나 지우지 않는다.
type ContainerFinder interface {
	Others(ctx context.Context) ([]model.OtherContainer, error) // compose 묶음별·이름순. Docker를 읽지 못하면 비어 있다
	Choices(ctx context.Context) ([]string, error)              // 외부 연결 칸에 제안할 돌고 있는 것 ("이름:포트")
	// Seed는 그 컨테이너를 저장소 서비스로 옮길 때 화면에 채울 값이다 — 환경 변수는 이름만. 없는 컨테이너면 model.ErrNotFound.
	Seed(ctx context.Context, name string) (model.ContainerSeed, error)
}

// DomainMover는 한 서비스의 주소와 웹서버 설정을 다른 서비스로 한 번에 옮긴다 — 넘겨받기가 성공했을 때 배포기가 부른다.
// to의 "넘겨받을 서비스" 표시도 함께 지운다. 옮긴 주소 수를 돌려준다.
type DomainMover interface {
	Move(ctx context.Context, from, to model.ServiceID) (moved int, err error)
}

// MonitorViewer는 서버 화면(자원 기록 그래프·일어난 일·서비스별 사용)과 관리 기록을 모은다.
type MonitorViewer interface {
	Monitor(ctx context.Context, r model.MetricRange) (model.MonitorView, error)
	Audit(ctx context.Context, n int) ([]model.AuditEntry, error) // 관리자가 한 일 — 최근 것부터
}

// MetricStore는 서버·서비스의 자원 사용을 남긴다 — 1분 값은 2일, 그 뒤로는 1시간 값(평균·최고)으로 30일.
type MetricStore interface {
	Add(ctx context.Context, at time.Time, points map[model.ServiceID]model.MetricPoint) error // 서비스 0은 서버
	Range(ctx context.Context, from, to time.Time) (map[model.ServiceID][]model.MetricPoint, error)
	Compact(ctx context.Context, now time.Time) error // 2일 지난 1분 값을 1시간 값으로, 30일 지난 것은 지운다
}

// AuditLog는 관리자가 한 일과 Naru가 본 일(멈춤·배포·디스크 …)을 남긴다 — 90일. 비밀 값은 담지 않는다.
type AuditLog interface {
	Record(ctx context.Context, e model.AuditEntry) error
	Recent(ctx context.Context, since time.Time, n int) ([]model.AuditEntry, error) // 최근 것부터
	Prune(ctx context.Context, before time.Time) error
}

// ServerStats는 서버의 CPU·메모리·디스크를 알려준다.
type ServerStats interface {
	Now() model.ServerSnapshot
}

// ── 도구 ─────────────────────────────────

// ImageBuilder는 빌드할 폴더(묶은 것)로 이미지를 만든다.
type ImageBuilder interface {
	// target은 Dockerfile의 단계 이름(FROM … AS web) — 비면 맨 마지막 단계 (Docker의 기본)
	Build(ctx context.Context, buildFolder io.Reader, tag, target string, log io.Writer) (model.ImageID, error)
}

// ImagePuller는 이미지를 받고 그 ID·열어둔 포트를 알려준다.
type ImagePuller interface {
	Pull(ctx context.Context, ref model.ImageRef, log io.Writer) (model.ImageDetails, error)
}

// ImageCleaner는 이미지가 있는지 보고, 지운다.
type ImageCleaner interface {
	Exists(ctx context.Context, id model.ImageID) bool
	Remove(ctx context.Context, ref string) error
}

// ContainerStarter는 컨테이너를 만들어 띄운다 (네트워크가 없으면 만든다).
type ContainerStarter interface {
	Start(ctx context.Context, spec model.ContainerSpec) error
}

// ContainerRemover는 컨테이너를 없앤다.
type ContainerRemover interface {
	Remove(ctx context.Context, name string) error
}

// ContainerSwitch는 컨테이너를 멈추고, 켜고, 다시 시작한다.
type ContainerSwitch interface {
	TurnOff(ctx context.Context, name string) error
	TurnOn(ctx context.Context, name string) error
	Restart(ctx context.Context, name string) error
}

// ContainerSweeper는 멈춘 컨테이너 하나를 지운다. 강제하지 않는다 — 돌고 있으면 model.ErrRunning.
// anonVolumes면 이름 없는 볼륨도 함께 (이름 있는 볼륨은 Docker도 지우지 않는다).
type ContainerSweeper interface {
	RemoveStopped(ctx context.Context, name string, anonVolumes bool) error
}

// NetworkStore는 이 서버의 네트워크를 읽고, 만들고, 지운다. 지우기는 강제하지 않는다 — 붙은 것이 있으면 model.ErrInUse.
type NetworkStore interface {
	Networks(ctx context.Context) ([]model.NetworkRow, error) // Locked는 비어 있다 — 보호는 화면 쪽이 정한다
	CreateNetwork(ctx context.Context, name model.NetworkName, internal bool) error
	RemoveNetwork(ctx context.Context, name string) error
}

// RemovalBoard는 여러 컨테이너 지우기다 — 확인 화면(Plan)을 먼저 그리고 지운다. 보호된 것은 건너뛴다.
type RemovalBoard interface {
	Plan(ctx context.Context, names []string) ([]model.RemovalRow, error)
	Remove(ctx context.Context, names []string, o model.RemoveOptions) (model.RemovalResult, error)
}

// NetworkBoard는 네트워크 화면과 컨테이너 상세의 붙이기·떼기다. 보호 규칙을 여기서 지킨다 (model.ErrProtected):
// 기본 네트워크는 다루지 않고, 앱 네트워크는 지우지 않으며, Naru 자신·웹서버·Naru 서비스의 네트워크는 건드리지 않는다.
type NetworkBoard interface {
	List(ctx context.Context) ([]model.NetworkRow, error)
	Create(ctx context.Context, name model.NetworkName, internal bool) error
	Remove(ctx context.Context, name string) error
	Attach(ctx context.Context, container string, network model.NetworkName, alias string) error
	Detach(ctx context.Context, container, network string) error
}

// DiskUsageReader는 이미지·볼륨과 크기·쓰는 컨테이너 수를 읽는다 (docker system df — 몇 초 걸린다).
type DiskUsageReader interface {
	DiskUsage(ctx context.Context) (model.DockerDisk, error)
}

// VolumeRemover는 볼륨 하나를 지운다. 강제하지 않는다 — 쓰는 컨테이너가 있으면 model.ErrInUse.
type VolumeRemover interface {
	RemoveVolume(ctx context.Context, name string) error
}

// UsageBoard는 지켜보기가 30초마다 읽은, 돌고 있는 모든 컨테이너의 CPU·메모리다.
type UsageBoard interface {
	Latest(container string) (model.ResourceUsage, bool)
}

// ContainerBoard는 컨테이너 화면이다 — 이 서버의 모든 컨테이너. 보호 규칙을 여기서 지킨다:
// Naru 자신·웹서버·Naru 서비스의 컨테이너는 model.ErrProtected, 돌고 있는 것을 지우면 model.ErrRunning.
type ContainerBoard interface {
	List(ctx context.Context) ([]model.ContainerGroup, error)                    // compose 묶음별·이름순. Docker를 읽지 못하면 오류
	Detail(ctx context.Context, name, query string) (model.ContainerView, error) // 없으면 model.ErrNotFound
	Act(ctx context.Context, name string, a model.ContainerAction) error
	ActProject(ctx context.Context, project string, a model.ContainerAction) error // restart·stop·start만 — 끝난 일회성 컨테이너는 건드리지 않는다
}

// StorageBoard는 이미지·볼륨 화면이다. 하나씩만 지운다 — 한꺼번에 정리(prune)는 없다.
type StorageBoard interface {
	Disk(ctx context.Context) (model.StorageView, error)
	RemoveImage(ctx context.Context, id model.ImageID) error // 쓰는 중이면 model.ErrInUse
	RemoveVolume(ctx context.Context, name string) error     // 쓰는 중이면 model.ErrInUse
}

// ContainerWatcher는 컨테이너 상태·로그, 이 서비스의 컨테이너 목록을 본다.
type ContainerWatcher interface {
	All(ctx context.Context) (model.ContainerStates, error)
	One(ctx context.Context, name string) (model.ContainerState, error)
	Logs(ctx context.Context, name string, lines int) (string, error)
	BelongingTo(ctx context.Context, id model.ServiceID) ([]string, error)
}

// CodeDownloader는 저장소 코드를 내려받는다.
type CodeDownloader interface {
	Download(ctx context.Context, from model.CodeSource, into string, log io.Writer) (model.Commit, error)
}

// WorkFolder는 잠깐 쓸 작업 폴더를 빌려주고, 그 안의 경로를 안전하게 찾아 준다.
type WorkFolder interface {
	Borrow(name string) (path string, giveBack func(), err error)
	Inside(root string, p model.FolderPath) (string, error) // 심볼릭 링크로 밖에 나가면 실패
}

// BuildContextPacker는 빌드할 폴더를 묶는다 (.git·.dockerignore 제외).
// extra는 폴더에 없어도 묶음에 넣을 파일(폴더 기준 경로 → 내용)이다 — .dockerignore와 상관없이 넣고, 같은 이름의 파일은 덮어쓴다.
type BuildContextPacker interface {
	Pack(folder string, extra map[string][]byte) io.ReadCloser
}

// DockerfilePortReader는 Dockerfile을 읽는다 — 빌드할 단계가 연 앱 포트(EXPOSE)와 단계 이름들. Dockerfile이 없으면 found가 거짓.
type DockerfilePortReader interface {
	Ports(folder, target string) (ports []model.Port, found bool) // target이 비면 맨 마지막 단계. 이어받은 단계(FROM 단계이름)의 EXPOSE도
	Stages(folder string) []string                                // "FROM … AS 이름"의 이름들, 적힌 순서대로
}

// SiteFiles는 정적 사이트 파일을 올리고·복사하고·지운다 (숨김 파일 제외).
type SiteFiles interface {
	Publish(from string, to model.SiteFolder) (count int, err error)
	Copy(from, to model.SiteFolder) error
	Exists(f model.SiteFolder) bool
	Prune(site model.ServiceName, keep int, live model.DeploymentID)
	RemoveSite(site model.ServiceName) error
}

// ContainerLogReader는 컨테이너가 찍은 최근 n줄을 시각과 함께 읽는다.
type ContainerLogReader interface {
	Recent(ctx context.Context, container string, n int) ([]model.LogLine, error)
}

// LogArchive는 지운 컨테이너의 앱 출력을 서비스·배포마다 남긴다 (압축 파일). 서비스마다 최근 10개·30일까지.
type LogArchive interface {
	Keep(s model.ServiceName, d model.DeploymentID, lines []model.LogLine) error
	List(s model.ServiceName) ([]model.LogArchiveEntry, error) // 최근 것부터
	Read(s model.ServiceName, d model.DeploymentID) ([]model.LogLine, error)
	RemoveAll(s model.ServiceName) error
}

// ComposeRunner는 Naru 이미지 안의 docker compose 실행 파일로 compose 프로젝트 하나를 다룬다.
type ComposeRunner interface {
	Build(ctx context.Context, p model.ComposeProject, log io.Writer) error // compose build --pull
	Up(ctx context.Context, p model.ComposeProject, log io.Writer) error    // compose up -d --remove-orphans
	Switch(ctx context.Context, p model.ComposeProject, on bool) error      // compose start · stop
	Down(ctx context.Context, p model.ComposeProject) error                 // 컨테이너·네트워크만 — 볼륨은 남긴다
}

// ProjectFolders는 Compose 프로젝트의 작업 폴더다 — 서비스마다 하나, 배포 사이에도 남는다 (compose의 상대 경로가 가리킨다).
// 서버와 Naru 컨테이너에서 같은 경로로 보여야 한다.
type ProjectFolders interface {
	Fresh(s model.ServiceName) (string, error)                                                                     // 코드를 받을 빈 폴더 (같은 디스크)
	Promote(s model.ServiceName, fresh string, env []byte, envAt model.FolderPath, c model.Commit) (string, error) // 작업 폴더에 그 자리에서 맞춘다 — 저장소 파일만 바꾸고 지운다. .env(600)는 envAt 폴더(첫 compose 파일 옆)에, 커밋 표시
	Commit(s model.ServiceName) string                                                                             // 지금 작업 폴더의 커밋 (없으면 빈 값)
	Dir(s model.ServiceName) string                                                                                // 작업 폴더 경로
	Remove(s model.ServiceName) error                                                                              // 저장소에서 온 파일만 지운다 — 컨테이너가 쓴 데이터는 남는다
}

// ContainerInspector는 컨테이너 하나의 환경 변수·볼륨·출처를 읽는다. 환경 변수 값은 비밀이다 — web·cli는 쓰지 않는다 (R10).
type ContainerInspector interface {
	Inspect(ctx context.Context, name string) (model.ContainerDetails, error) // 없는 컨테이너면 model.ErrNotFound
}

// NetworkJoiner는 컨테이너가 붙은 네트워크를 알려주고, 컨테이너를 네트워크에 붙이고 뗀다.
type NetworkJoiner interface {
	NetworksOf(ctx context.Context, container string) ([]model.DockerNetwork, error) // 없는 컨테이너면 model.ErrNotFound
	Join(ctx context.Context, network, container string) error                       // 이미 붙어 있으면 그대로
	JoinAs(ctx context.Context, network, container string, aliases []string) error   // 별칭을 주어 붙인다 (이미 붙어 있으면 그대로)
	Leave(ctx context.Context, network, container string) error
}

// UsageReader는 컨테이너 하나의 CPU·메모리 사용량을 읽는다. 1초쯤 걸린다 — 지켜보기 고리에서만 부른다.
type UsageReader interface {
	Usage(ctx context.Context, container string) (model.ResourceUsage, error)
}

// AccessLogReader는 웹서버가 남긴 요청 기록에서 그 주소들의 최근 n개를 읽는다. 아직 기록이 없으면 빈 목록.
type AccessLogReader interface {
	Recent(ctx context.Context, hosts []string, n int) ([]model.LogLine, error)
}

// AlertSender는 알림 하나를 그 주소의 형식(Discord·Slack·일반 JSON)으로 보낸다. 오래 걸리면 끊는다.
type AlertSender interface {
	Send(ctx context.Context, ch model.AlertChannel, a model.Alert) error
}

// SnippetCompiler는 고급 칸의 Caddyfile 지시어(사이트 블록 안쪽)를 웹서버 형식으로 바꾼다.
// 그 사이트의 경로 처리만 꺼내고, 그 밖(TLS·관리·포트·다른 사이트)은 ignored로 알려준다.
type SnippetCompiler interface {
	Compile(ctx context.Context, caddyfile string) (compiled []byte, ignored []string, err error)
}

// PortChecker는 그 주소의 포트가 응답하는지 본다.
type PortChecker interface {
	Answers(ctx context.Context, host string, port model.Port) error
}

// DNSChecker는 도메인이 이 서버를 가리키는지 본다.
type DNSChecker interface {
	PointsHere(ctx context.Context, d model.DomainName, thisServer string) model.DNSAnswer
}

// EventPublisher는 일어난 일을 알린다.
type EventPublisher interface {
	Publish(e model.Event)
}

// EventSubscriber는 일어난 일을 듣는다.
type EventSubscriber interface {
	Subscribe(listen func(model.Event))
}

// Clock은 지금 시각이다.
type Clock interface {
	Now() time.Time
}

// RandomTokens는 난수 문자열(16진수)이다.
type RandomTokens interface {
	New(bytes int) string
}
