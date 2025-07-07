package device

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"net"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"time"
)

// DeviceFingerprint 设备指纹生成器
type DeviceFingerprint struct {
	CacheTimeout time.Duration
	cachedKey    string
	cacheTime    time.Time
}

// NewDeviceFingerprint 创建设备指纹生成器
func NewDeviceFingerprint() *DeviceFingerprint {
	return &DeviceFingerprint{
		CacheTimeout: 30 * time.Minute, // 缓存30分钟
	}
}

// GenerateKey 生成设备特征密钥
func (d *DeviceFingerprint) GenerateKey() (string, error) {
	// 检查缓存
	if d.cachedKey != "" && time.Since(d.cacheTime) < d.CacheTimeout {
		return d.cachedKey, nil
	}

	// 收集设备特征信息
	features := []string{}

	// 1. 操作系统信息
	osInfo := d.getOSInfo()
	features = append(features, osInfo...)

	// 2. 硬件信息
	hwInfo := d.getHardwareInfo()
	features = append(features, hwInfo...)

	// 3. 网络信息
	netInfo := d.getNetworkInfo()
	features = append(features, netInfo...)

	// 4. 文件系统信息
	fsInfo := d.getFileSystemInfo()
	features = append(features, fsInfo...)

	// 5. 进程信息
	procInfo := d.getProcessInfo()
	features = append(features, procInfo...)

	// 排序确保一致性
	sort.Strings(features)

	// 组合所有特征
	combined := strings.Join(features, "|")

	// 生成SHA256哈希
	hash := sha256.Sum256([]byte(combined))
	key := hex.EncodeToString(hash[:])

	// 缓存结果
	d.cachedKey = key
	d.cacheTime = time.Now()

	return key, nil
}

// getOSInfo 获取操作系统信息
func (d *DeviceFingerprint) getOSInfo() []string {
	info := []string{
		"os:" + runtime.GOOS,
		"arch:" + runtime.GOARCH,
		"version:" + runtime.Version(),
	}

	// 获取主机名
	if hostname, err := os.Hostname(); err == nil {
		info = append(info, "hostname:"+hostname)
	}

	// 获取用户名
	if username, ok := os.LookupEnv("USER"); ok {
		info = append(info, "user:"+username)
	} else if username, ok := os.LookupEnv("USERNAME"); ok {
		info = append(info, "user:"+username)
	}

	return info
}

// getHardwareInfo 获取硬件信息
func (d *DeviceFingerprint) getHardwareInfo() []string {
	info := []string{
		"cpu_count:" + strconv.Itoa(runtime.NumCPU()),
	}

	// 获取CPU信息（跨平台）
	if cpuInfo := d.getCPUInfo(); cpuInfo != "" {
		info = append(info, "cpu_info:"+cpuInfo)
	}

	// 获取内存信息
	if memInfo := d.getMemoryInfo(); memInfo != "" {
		info = append(info, "memory_info:"+memInfo)
	}

	// 获取磁盘信息
	if diskInfo := d.getDiskInfo(); diskInfo != "" {
		info = append(info, "disk_info:"+diskInfo)
	}

	return info
}

// getNetworkInfo 获取网络信息
func (d *DeviceFingerprint) getNetworkInfo() []string {
	info := []string{}

	// 获取网络接口
	interfaces, err := net.Interfaces()
	if err == nil {
		for _, iface := range interfaces {
			if iface.HardwareAddr != nil {
				info = append(info, "mac:"+iface.HardwareAddr.String())
			}
		}
	}

	// 获取IP地址
	if ips := d.getLocalIPs(); len(ips) > 0 {
		for _, ip := range ips {
			info = append(info, "ip:"+ip)
		}
	}

	return info
}

// getFileSystemInfo 获取文件系统信息
func (d *DeviceFingerprint) getFileSystemInfo() []string {
	info := []string{}

	// 获取当前工作目录
	if wd, err := os.Getwd(); err == nil {
		info = append(info, "workdir:"+wd)
	}

	// 获取可执行文件路径
	if exe, err := os.Executable(); err == nil {
		info = append(info, "executable:"+exe)
	}

	// 获取磁盘序列号（如果可用）
	if diskSerial := d.getDiskSerial(); diskSerial != "" {
		info = append(info, "disk_serial:"+diskSerial)
	}

	return info
}

// getProcessInfo 获取进程信息
func (d *DeviceFingerprint) getProcessInfo() []string {
	info := []string{
		"pid:" + strconv.Itoa(os.Getpid()),
		"ppid:" + strconv.Itoa(os.Getppid()),
	}

	return info
}

// getCPUInfo 获取CPU信息
func (d *DeviceFingerprint) getCPUInfo() string {
	switch runtime.GOOS {
	case "linux":
		return d.getCPUInfoLinux()
	case "darwin":
		return d.getCPUInfoMac()
	case "windows":
		return d.getCPUInfoWindows()
	default:
		return ""
	}
}

// getCPUInfoLinux Linux系统CPU信息
func (d *DeviceFingerprint) getCPUInfoLinux() string {
	if data, err := os.ReadFile("/proc/cpuinfo"); err == nil {
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "model name") {
				parts := strings.Split(line, ":")
				if len(parts) > 1 {
					return strings.TrimSpace(parts[1])
				}
			}
		}
	}
	return ""
}

// getCPUInfoMac Mac系统CPU信息
func (d *DeviceFingerprint) getCPUInfoMac() string {
	if output, err := exec.Command("sysctl", "-n", "machdep.cpu.brand_string").Output(); err == nil {
		return strings.TrimSpace(string(output))
	}
	return ""
}

// getCPUInfoWindows Windows系统CPU信息
func (d *DeviceFingerprint) getCPUInfoWindows() string {
	if output, err := exec.Command("wmic", "cpu", "get", "name", "/value").Output(); err == nil {
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "Name=") {
				return strings.TrimSpace(strings.TrimPrefix(line, "Name="))
			}
		}
	}
	return ""
}

// getMemoryInfo 获取内存信息
func (d *DeviceFingerprint) getMemoryInfo() string {
	switch runtime.GOOS {
	case "linux":
		return d.getMemoryInfoLinux()
	case "darwin":
		return d.getMemoryInfoMac()
	case "windows":
		return d.getMemoryInfoWindows()
	default:
		return ""
	}
}

// getMemoryInfoLinux Linux系统内存信息
func (d *DeviceFingerprint) getMemoryInfoLinux() string {
	if data, err := os.ReadFile("/proc/meminfo"); err == nil {
		lines := strings.Split(string(data), "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "MemTotal:") {
				return strings.TrimSpace(line)
			}
		}
	}
	return ""
}

// getMemoryInfoMac Mac系统内存信息
func (d *DeviceFingerprint) getMemoryInfoMac() string {
	if output, err := exec.Command("sysctl", "-n", "hw.memsize").Output(); err == nil {
		return strings.TrimSpace(string(output))
	}
	return ""
}

// getMemoryInfoWindows Windows系统内存信息
func (d *DeviceFingerprint) getMemoryInfoWindows() string {
	if output, err := exec.Command("wmic", "computersystem", "get", "TotalPhysicalMemory", "/value").Output(); err == nil {
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "TotalPhysicalMemory=") {
				return strings.TrimSpace(strings.TrimPrefix(line, "TotalPhysicalMemory="))
			}
		}
	}
	return ""
}

// getDiskInfo 获取磁盘信息
func (d *DeviceFingerprint) getDiskInfo() string {
	switch runtime.GOOS {
	case "linux":
		return d.getDiskInfoLinux()
	case "darwin":
		return d.getDiskInfoMac()
	case "windows":
		return d.getDiskInfoWindows()
	default:
		return ""
	}
}

// getDiskInfoLinux Linux系统磁盘信息
func (d *DeviceFingerprint) getDiskInfoLinux() string {
	if output, err := exec.Command("df", "-h", "/").Output(); err == nil {
		lines := strings.Split(string(output), "\n")
		if len(lines) > 1 {
			return strings.TrimSpace(lines[1])
		}
	}
	return ""
}

// getDiskInfoMac Mac系统磁盘信息
func (d *DeviceFingerprint) getDiskInfoMac() string {
	if output, err := exec.Command("df", "-h", "/").Output(); err == nil {
		lines := strings.Split(string(output), "\n")
		if len(lines) > 1 {
			return strings.TrimSpace(lines[1])
		}
	}
	return ""
}

// getDiskInfoWindows Windows系统磁盘信息
func (d *DeviceFingerprint) getDiskInfoWindows() string {
	if output, err := exec.Command("wmic", "logicaldisk", "get", "size", "/value").Output(); err == nil {
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "Size=") {
				return strings.TrimSpace(strings.TrimPrefix(line, "Size="))
			}
		}
	}
	return ""
}

// getDiskSerial 获取磁盘序列号
func (d *DeviceFingerprint) getDiskSerial() string {
	switch runtime.GOOS {
	case "linux":
		return d.getDiskSerialLinux()
	case "darwin":
		return d.getDiskSerialMac()
	case "windows":
		return d.getDiskSerialWindows()
	default:
		return ""
	}
}

// getDiskSerialLinux Linux系统磁盘序列号
func (d *DeviceFingerprint) getDiskSerialLinux() string {
	if output, err := exec.Command("lsblk", "-n", "-o", "SERIAL").Output(); err == nil {
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			line = strings.TrimSpace(line)
			if line != "" {
				return line
			}
		}
	}
	return ""
}

// getDiskSerialMac Mac系统磁盘序列号
func (d *DeviceFingerprint) getDiskSerialMac() string {
	if output, err := exec.Command("system_profiler", "SPStorageDataType").Output(); err == nil {
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			if strings.Contains(line, "Serial Number:") {
				parts := strings.Split(line, ":")
				if len(parts) > 1 {
					return strings.TrimSpace(parts[1])
				}
			}
		}
	}
	return ""
}

// getDiskSerialWindows Windows系统磁盘序列号
func (d *DeviceFingerprint) getDiskSerialWindows() string {
	if output, err := exec.Command("wmic", "diskdrive", "get", "serialnumber", "/value").Output(); err == nil {
		lines := strings.Split(string(output), "\n")
		for _, line := range lines {
			if strings.HasPrefix(line, "SerialNumber=") {
				serial := strings.TrimSpace(strings.TrimPrefix(line, "SerialNumber="))
				if serial != "" {
					return serial
				}
			}
		}
	}
	return ""
}

// getLocalIPs 获取本机IP地址
func (d *DeviceFingerprint) getLocalIPs() []string {
	var ips []string

	interfaces, err := net.Interfaces()
	if err != nil {
		return ips
	}

	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 {
			continue // 跳过关闭的接口
		}
		if iface.Flags&net.FlagLoopback != 0 {
			continue // 跳过回环接口
		}

		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}

		for _, addr := range addrs {
			var ip net.IP
			switch v := addr.(type) {
			case *net.IPNet:
				ip = v.IP
			case *net.IPAddr:
				ip = v.IP
			}

			if ip == nil || ip.IsLoopback() {
				continue
			}

			ip = ip.To4()
			if ip == nil {
				continue // 跳过IPv6地址
			}

			ips = append(ips, ip.String())
		}
	}

	return ips
}

// GetDebugInfo 获取调试信息（用于排查问题）
func (d *DeviceFingerprint) GetDebugInfo() map[string]interface{} {
	info := map[string]interface{}{
		"os_info":         d.getOSInfo(),
		"hardware_info":   d.getHardwareInfo(),
		"network_info":    d.getNetworkInfo(),
		"filesystem_info": d.getFileSystemInfo(),
		"process_info":    d.getProcessInfo(),
		"cached_key":      d.cachedKey != "",
		"cache_time":      d.cacheTime.Format("2006-01-02 15:04:05"),
	}

	return info
}

// ValidateKey 验证生成的密钥
func (d *DeviceFingerprint) ValidateKey(key string) error {
	if len(key) != 64 { // SHA256十六进制长度
		return fmt.Errorf("密钥长度无效: %d, 期望: 64", len(key))
	}

	// 验证是否为有效的十六进制字符串
	if _, err := hex.DecodeString(key); err != nil {
		return fmt.Errorf("密钥格式无效: %v", err)
	}

	return nil
}

// ClearCache 清除缓存
func (d *DeviceFingerprint) ClearCache() {
	d.cachedKey = ""
	d.cacheTime = time.Time{}
}
