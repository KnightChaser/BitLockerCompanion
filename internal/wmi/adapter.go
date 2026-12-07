//go:build windows

package wmi

import (
	"context"
	"errors"
	"fmt"
	"os"
	"runtime"
	"strconv"
	"sync"
	"time"

	"github.com/KnightChaser/BitLockerCompanion/internal/volume"
	"github.com/go-ole/go-ole"
	"github.com/go-ole/go-ole/oleutil"
)

type workerTask func()

// Adapter implements volume.VolumeProvider using a dedicated, serialized COM/WMI worker thread.
type Adapter struct {
	tasks     chan workerTask
	done      chan struct{}
	closeOnce sync.Once
}

// NewAdapter starts the dedicated COM/WMI worker goroutine and returns an Adapter.
func NewAdapter() *Adapter {
	a := &Adapter{
		tasks: make(chan workerTask, 8),
		done:  make(chan struct{}),
	}
	go a.worker()
	return a
}

func (a *Adapter) runOnWorker(ctx context.Context, fn func()) error {
	done := make(chan struct{})
	task := func() {
		defer close(done)
		fn()
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-a.done:
		return errors.New("wmi adapter is closed")
	case a.tasks <- task:
	}
	select {
	case <-ctx.Done():
		return ctx.Err()
	case <-a.done:
		return errors.New("wmi adapter closed during request")
	case <-done:
		return nil
	}
}

// ListVolumes enumerates local drive-letter volumes and read-only BitLocker state.
func (a *Adapter) ListVolumes(ctx context.Context) ([]volume.VolumeSnapshot, error) {
	var vols []volume.VolumeSnapshot
	var err error
	if werr := a.runOnWorker(ctx, func() {
		vols, err = enumerateLocalVolumes()
	}); werr != nil {
		return nil, werr
	}
	return vols, err
}

// LockVolume invokes Win32_EncryptableVolume.Lock with ForceDismount=false.
func (a *Adapter) LockVolume(ctx context.Context, volumeID string) volume.ProviderCallResult {
	var res volume.ProviderCallResult
	if err := a.runOnWorker(ctx, func() {
		res = execEncryptableMutation(volumeID, "Lock", map[string]interface{}{"ForceDismount": false})
	}); err != nil {
		return volume.ProviderCallResult{Err: err}
	}
	return res
}

// ForceLockVolume invokes Win32_EncryptableVolume.Lock with ForceDismount=true.
func (a *Adapter) ForceLockVolume(ctx context.Context, volumeID string) volume.ProviderCallResult {
	var res volume.ProviderCallResult
	if err := a.runOnWorker(ctx, func() {
		res = execEncryptableMutation(volumeID, "Lock", map[string]interface{}{"ForceDismount": true})
	}); err != nil {
		return volume.ProviderCallResult{Err: err}
	}
	return res
}

// UnlockWithPassphrase invokes Win32_EncryptableVolume.UnlockWithPassphrase.
func (a *Adapter) UnlockWithPassphrase(ctx context.Context, volumeID string, passphrase string) volume.ProviderCallResult {
	var res volume.ProviderCallResult
	if err := a.runOnWorker(ctx, func() {
		res = execEncryptableMutation(volumeID, "UnlockWithPassphrase", map[string]interface{}{"Passphrase": passphrase})
	}); err != nil {
		return volume.ProviderCallResult{Err: err}
	}
	return res
}

// UnlockWithNumericalPassword invokes Win32_EncryptableVolume.UnlockWithNumericalPassword.
func (a *Adapter) UnlockWithNumericalPassword(ctx context.Context, volumeID string, recoveryPassword string) volume.ProviderCallResult {
	var res volume.ProviderCallResult
	if err := a.runOnWorker(ctx, func() {
		res = execEncryptableMutation(volumeID, "UnlockWithNumericalPassword", map[string]interface{}{"NumericalPassword": recoveryPassword})
	}); err != nil {
		return volume.ProviderCallResult{Err: err}
	}
	return res
}

// Close shuts down the dedicated COM worker goroutine.
func (a *Adapter) Close() error {
	a.closeOnce.Do(func() {
		close(a.done)
	})
	return nil
}

func (a *Adapter) worker() {
	runtime.LockOSThread()
	defer runtime.UnlockOSThread()

	_ = ole.CoInitializeEx(0, ole.COINIT_MULTITHREADED)
	defer ole.CoUninitialize()

	for {
		select {
		case <-a.done:
			return
		case task := <-a.tasks:
			task()
		}
	}
}

func enumerateLocalVolumes() ([]volume.VolumeSnapshot, error) {
	now := time.Now().UTC()

	unknown, err := oleutil.CreateObject("WbemScripting.SWbemLocator")
	if err != nil {
		return nil, fmt.Errorf("CreateObject(WbemScripting.SWbemLocator): %w", err)
	}
	defer unknown.Release()

	locator, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return nil, fmt.Errorf("QueryInterface(IDispatch): %w", err)
	}
	defer locator.Release()

	// Local machine only (".").
	cimv2Var, err := oleutil.CallMethod(locator, "ConnectServer", ".", `ROOT\CIMV2`)
	if err != nil {
		return nil, fmt.Errorf("ConnectServer(ROOT\\CIMV2): %w", err)
	}
	cimv2 := cimv2Var.ToIDispatch()
	defer cimv2Var.Clear()

	osDrive := detectOSDrive(cimv2)

	disks, err := queryLogicalDisks(cimv2, osDrive, now)
	if err != nil {
		return nil, err
	}

	blVar, err := oleutil.CallMethod(locator, "ConnectServer", ".", `ROOT\CIMV2\Security\MicrosoftVolumeEncryption`)
	if err != nil {
		// Provider unavailable (e.g., non-elevated): return logical disks with Unknown detection state.
		for i := range disks {
			disks[i].DetectionState = volume.DetectionUnknown
			disks[i].FieldErrors = append(disks[i].FieldErrors, volume.FieldError{
				Field:   "provider",
				Message: err.Error(),
			})
			disks[i].Eligibility, disks[i].EligibilityReason = volume.EvaluateEligibility(disks[i], false)
		}
		return disks, nil
	}
	blSvc := blVar.ToIDispatch()
	defer blVar.Clear()

	enrichWithBitLocker(blSvc, disks)
	return disks, nil
}

func detectOSDrive(cimv2 *ole.IDispatch) string {
	resVar, err := oleutil.CallMethod(cimv2, "ExecQuery", "SELECT SystemDrive FROM Win32_OperatingSystem")
	if err == nil {
		defer resVar.Clear()
		res := resVar.ToIDispatch()
		_ = forEachSWbemObject(res, func(obj *ole.IDispatch) {
			if sd, ok := getStringProp(obj, "SystemDrive"); ok && sd != "" {
				// handled below
				_ = sd
			}
		})
		// Re-query cleanly to extract first non-empty SystemDrive.
		var osDrive string
		_ = forEachSWbemObject(res, func(obj *ole.IDispatch) {
			if osDrive == "" {
				if sd, ok := getStringProp(obj, "SystemDrive"); ok && sd != "" {
					osDrive = volume.NormalizeDriveLetter(sd)
				}
			}
		})
		if osDrive != "" {
			return osDrive
		}
	}
	if envSD := os.Getenv("SystemDrive"); envSD != "" {
		return volume.NormalizeDriveLetter(envSD)
	}
	return ""
}

func queryLogicalDisks(cimv2 *ole.IDispatch, osDrive string, now time.Time) ([]volume.VolumeSnapshot, error) {
	disksVar, err := oleutil.CallMethod(cimv2, "ExecQuery", "SELECT DeviceID, DriveType, VolumeName, Size FROM Win32_LogicalDisk")
	if err != nil {
		return nil, fmt.Errorf("ExecQuery(Win32_LogicalDisk): %w", err)
	}
	defer disksVar.Clear()

	var out []volume.VolumeSnapshot
	err = forEachSWbemObject(disksVar.ToIDispatch(), func(obj *ole.IDispatch) {
		devID, ok := getStringProp(obj, "DeviceID")
		if !ok || devID == "" {
			return
		}
		letter := volume.NormalizeDriveLetter(devID)
		dtCode, _ := getUint32Prop(obj, "DriveType")
		dt := volume.MapDriveType(dtCode)

		var labelPtr *string
		if lbl, ok := getStringProp(obj, "VolumeName"); ok && lbl != "" {
			labelPtr = &lbl
		}
		var capPtr *string
		if sz, ok := getStringProp(obj, "Size"); ok && sz != "" {
			capPtr = &sz
		}

		out = append(out, volume.VolumeSnapshot{
			VolumeID:       letter,
			DriveLetter:    letter,
			Label:          labelPtr,
			CapacityBytes:  capPtr,
			DriveType:      dt,
			IsOSVolume:     osDrive != "" && letter == osDrive,
			DetectionState: volume.DetectionUnknown,
			ObservedAt:     now,
		})
	})
	if err != nil {
		return nil, err
	}
	return out, nil
}

func enrichWithBitLocker(blSvc *ole.IDispatch, disks []volume.VolumeSnapshot) {
	evVar, err := oleutil.CallMethod(blSvc, "ExecQuery", "SELECT DeviceID, DriveLetter FROM Win32_EncryptableVolume")
	if err != nil {
		for i := range disks {
			disks[i].FieldErrors = append(disks[i].FieldErrors, volume.FieldError{
				Field:   "Win32_EncryptableVolume",
				Message: err.Error(),
			})
			disks[i].Eligibility, disks[i].EligibilityReason = volume.EvaluateEligibility(disks[i], false)
		}
		return
	}
	defer evVar.Clear()

	byLetter := make(map[string]int, len(disks))
	for i := range disks {
		byLetter[disks[i].DriveLetter] = i
	}

	matched := make(map[int]bool, len(disks))
	_ = forEachSWbemObject(evVar.ToIDispatch(), func(obj *ole.IDispatch) {
		dl, ok := getStringProp(obj, "DriveLetter")
		if !ok || dl == "" {
			return
		}
		idx, exists := byLetter[volume.NormalizeDriveLetter(dl)]
		if !exists {
			return
		}
		matched[idx] = true
		if guid, ok := getStringProp(obj, "DeviceID"); ok && guid != "" {
			disks[idx].VolumeID = guid
		}
		populateEncryptableVolume(&disks[idx], obj)
		disks[idx].DetectionState = volume.DeriveDetectionState(true, disks[idx].LockStatus, disks[idx].ConversionStatus)
		disks[idx].Eligibility, disks[idx].EligibilityReason = volume.EvaluateEligibility(disks[idx], true)
	})

	for i := range disks {
		if !matched[i] {
			// Absent WMI record alone must never be inferred as Unencrypted.
			disks[i].DetectionState = volume.DeriveDetectionState(false, nil, nil)
			disks[i].Eligibility, disks[i].EligibilityReason = volume.EvaluateEligibility(disks[i], true)
		}
	}
}

func populateEncryptableVolume(snap *volume.VolumeSnapshot, obj *ole.IDispatch) {
	if out, ok := execWMIMethod(obj, "GetLockStatus", snap); ok {
		defer out.Clear()
		if code, ok := getUint32Prop(out.ToIDispatch(), "LockStatus"); ok {
			mapped := volume.MapLockStatus(code)
			snap.LockStatus = &mapped
			snap.LockStatusRaw = &code
		}
	}
	if out, ok := execWMIMethod(obj, "GetProtectionStatus", snap); ok {
		defer out.Clear()
		if code, ok := getUint32Prop(out.ToIDispatch(), "ProtectionStatus"); ok {
			mapped := volume.MapProtectionStatus(code)
			snap.ProtectionStatus = &mapped
			snap.ProtectionStatusRaw = &code
		}
	}
	if out, ok := execWMIMethod(obj, "GetEncryptionMethod", snap); ok {
		defer out.Clear()
		if code, ok := getUint32Prop(out.ToIDispatch(), "EncryptionMethod"); ok {
			mapped := volume.MapEncryptionMethod(code)
			snap.EncryptionMethod = &mapped
			snap.EncryptionMethodRaw = &code
		}
	}
	if out, ok := execWMIMethod(obj, "GetConversionStatus", snap); ok {
		defer out.Clear()
		outDisp := out.ToIDispatch()
		if code, ok := getUint32Prop(outDisp, "ConversionStatus"); ok {
			mapped := volume.MapConversionStatus(code)
			snap.ConversionStatus = &mapped
			snap.ConversionStatusRaw = &code
		}
		if pct, ok := getFloat64Prop(outDisp, "EncryptionPercentage"); ok {
			snap.EncryptionPercentage = &pct
		}
	}
	if out, ok := execWMIMethod(obj, "IsAutoUnlockEnabled", snap); ok {
		defer out.Clear()
		if b, ok := getBoolProp(out.ToIDispatch(), "IsAutoUnlockEnabled"); ok {
			snap.AutoUnlockEnabled = &b
		}
	}
	populateProtectorTypes(obj, snap)
}

func populateProtectorTypes(obj *ole.IDispatch, snap *volume.VolumeSnapshot) {
	out, ok := execWMIMethodWithParams(obj, "GetKeyProtectors", map[string]interface{}{"KeyProtectorType": uint32(0)}, snap)
	if !ok {
		return
	}
	defer out.Clear()

	idsVar, err := oleutil.GetProperty(out.ToIDispatch(), "VolumeKeyProtectorID")
	if err != nil {
		return
	}
	defer idsVar.Clear()

	if idsVar.VT == ole.VT_NULL || idsVar.VT == ole.VT_EMPTY || idsVar.VT&ole.VT_ARRAY == 0 {
		return
	}
	arr := idsVar.ToArray()
	if arr == nil {
		return
	}
	vals := arr.ToValueArray()
	if len(vals) == 0 {
		return
	}

	seen := make(map[volume.KeyProtectorType]bool, len(vals))
	for _, v := range vals {
		id, ok := v.(string)
		if !ok || id == "" {
			continue
		}
		tOut, ok := execWMIMethodWithParams(obj, "GetKeyProtectorType", map[string]interface{}{"VolumeKeyProtectorID": id}, snap)
		if !ok {
			continue
		}
		code, ok := getUint32Prop(tOut.ToIDispatch(), "KeyProtectorType")
		_ = tOut.Clear()
		if !ok {
			continue
		}
		pt := volume.MapKeyProtectorType(code)
		if !seen[pt] {
			seen[pt] = true
			snap.ProtectorTypes = append(snap.ProtectorTypes, pt)
		}
	}
}

func execWMIMethodWithParams(obj *ole.IDispatch, method string, params map[string]interface{}, snap *volume.VolumeSnapshot) (*ole.VARIANT, bool) {
	methodsVar, err := oleutil.GetProperty(obj, "Methods_")
	if err != nil {
		return nil, false
	}
	defer methodsVar.Clear()

	methodVar, err := oleutil.CallMethod(methodsVar.ToIDispatch(), "Item", method)
	if err != nil {
		return nil, false
	}
	defer methodVar.Clear()

	inParamsVar, err := oleutil.GetProperty(methodVar.ToIDispatch(), "InParameters")
	if err != nil {
		return nil, false
	}
	defer inParamsVar.Clear()

	spawnVar, err := oleutil.CallMethod(inParamsVar.ToIDispatch(), "SpawnInstance_")
	if err != nil {
		return nil, false
	}
	defer spawnVar.Clear()
	inInst := spawnVar.ToIDispatch()

	for k, v := range params {
		if _, err := oleutil.PutProperty(inInst, k, v); err != nil {
			return nil, false
		}
	}

	outVar, err := oleutil.CallMethod(obj, "ExecMethod_", method, inInst)
	if err != nil {
		snap.FieldErrors = append(snap.FieldErrors, volume.FieldError{
			Field:   method,
			Message: err.Error(),
		})
		return nil, false
	}
	if rc, ok := getUint32Prop(outVar.ToIDispatch(), "ReturnValue"); ok && rc != 0 {
		snap.FieldErrors = append(snap.FieldErrors, volume.FieldError{
			Field:      method,
			ReturnCode: &rc,
			Message:    fmt.Sprintf("WMI ReturnValue 0x%08X", rc),
		})
		_ = outVar.Clear()
		return nil, false
	}
	return outVar, true
}

func execEncryptableMutation(volumeID, method string, params map[string]interface{}) volume.ProviderCallResult {
	unknown, err := oleutil.CreateObject("WbemScripting.SWbemLocator")
	if err != nil {
		return volume.ProviderCallResult{Err: err}
	}
	defer unknown.Release()

	locator, err := unknown.QueryInterface(ole.IID_IDispatch)
	if err != nil {
		return volume.ProviderCallResult{Err: err}
	}
	defer locator.Release()

	blVar, err := oleutil.CallMethod(locator, "ConnectServer", ".", `ROOT\CIMV2\Security\MicrosoftVolumeEncryption`)
	if err != nil {
		return volume.ProviderCallResult{Err: err}
	}
	blSvc := blVar.ToIDispatch()
	defer blVar.Clear()

	evVar, err := oleutil.CallMethod(blSvc, "ExecQuery", "SELECT DeviceID FROM Win32_EncryptableVolume")
	if err != nil {
		return volume.ProviderCallResult{Err: err}
	}
	defer evVar.Clear()

	var target *ole.IDispatch
	_ = forEachSWbemObject(evVar.ToIDispatch(), func(obj *ole.IDispatch) {
		if target != nil {
			return
		}
		if devID, ok := getStringProp(obj, "DeviceID"); ok && devID == volumeID {
			obj.AddRef()
			target = obj
		}
	})
	if target == nil {
		return volume.ProviderCallResult{Err: errors.New("encryptable volume not found")}
	}
	defer target.Release()

	methodsVar, err := oleutil.GetProperty(target, "Methods_")
	if err != nil {
		return volume.ProviderCallResult{Err: err}
	}
	defer methodsVar.Clear()

	methodVar, err := oleutil.CallMethod(methodsVar.ToIDispatch(), "Item", method)
	if err != nil {
		return volume.ProviderCallResult{Err: err}
	}
	defer methodVar.Clear()

	inParamsVar, err := oleutil.GetProperty(methodVar.ToIDispatch(), "InParameters")
	if err != nil {
		return volume.ProviderCallResult{Err: err}
	}
	defer inParamsVar.Clear()

	spawnVar, err := oleutil.CallMethod(inParamsVar.ToIDispatch(), "SpawnInstance_")
	if err != nil {
		return volume.ProviderCallResult{Err: err}
	}
	defer spawnVar.Clear()
	inInst := spawnVar.ToIDispatch()

	for k, v := range params {
		if _, err := oleutil.PutProperty(inInst, k, v); err != nil {
			return volume.ProviderCallResult{Err: err}
		}
	}

	outVar, err := oleutil.CallMethod(target, "ExecMethod_", method, inInst)
	if err != nil {
		return volume.ProviderCallResult{Err: err}
	}
	defer outVar.Clear()

	rc, _ := getUint32Prop(outVar.ToIDispatch(), "ReturnValue")
	return volume.ProviderCallResult{ReturnCode: rc}
}

func execWMIMethod(obj *ole.IDispatch, method string, snap *volume.VolumeSnapshot) (*ole.VARIANT, bool) {
	outVar, err := oleutil.CallMethod(obj, "ExecMethod_", method)
	if err != nil {
		snap.FieldErrors = append(snap.FieldErrors, volume.FieldError{
			Field:   method,
			Message: err.Error(),
		})
		return nil, false
	}
	if rc, ok := getUint32Prop(outVar.ToIDispatch(), "ReturnValue"); ok && rc != 0 {
		snap.FieldErrors = append(snap.FieldErrors, volume.FieldError{
			Field:      method,
			ReturnCode: &rc,
			Message:    fmt.Sprintf("WMI ReturnValue 0x%08X", rc),
		})
		_ = outVar.Clear()
		return nil, false
	}
	return outVar, true
}

func forEachSWbemObject(col *ole.IDispatch, fn func(*ole.IDispatch)) error {
	enumVar, err := oleutil.GetProperty(col, "_NewEnum")
	if err != nil {
		return err
	}
	defer enumVar.Clear()

	enum, err := enumVar.ToIUnknown().IEnumVARIANT(ole.IID_IEnumVariant)
	if err != nil {
		return err
	}
	defer enum.Release()

	for {
		item, fetched, err := enum.Next(1)
		if err != nil || fetched == 0 {
			break
		}
		func() {
			defer item.Clear()
			if item.VT == ole.VT_DISPATCH {
				fn(item.ToIDispatch())
			}
		}()
	}
	return nil
}

func getStringProp(obj *ole.IDispatch, name string) (string, bool) {
	v, err := oleutil.GetProperty(obj, name)
	if err != nil {
		return "", false
	}
	defer v.Clear()
	if v.VT == ole.VT_NULL || v.VT == ole.VT_EMPTY {
		return "", false
	}
	return v.ToString(), true
}

func getUint32Prop(obj *ole.IDispatch, name string) (uint32, bool) {
	v, err := oleutil.GetProperty(obj, name)
	if err != nil {
		return 0, false
	}
	defer v.Clear()
	if v.VT == ole.VT_NULL || v.VT == ole.VT_EMPTY {
		return 0, false
	}
	if v.VT == ole.VT_BSTR {
		n, err := strconv.ParseUint(v.ToString(), 10, 32)
		if err != nil {
			return 0, false
		}
		return uint32(n), true
	}
	return uint32(v.Val), true
}

func getFloat64Prop(obj *ole.IDispatch, name string) (float64, bool) {
	v, err := oleutil.GetProperty(obj, name)
	if err != nil {
		return 0, false
	}
	defer v.Clear()
	if v.VT == ole.VT_NULL || v.VT == ole.VT_EMPTY {
		return 0, false
	}
	switch v.VT {
	case ole.VT_R4, ole.VT_R8:
		return float64(v.Val), true
	default:
		if n, err := strconv.ParseFloat(v.ToString(), 64); err == nil {
			return n, true
		}
		return float64(v.Val), true
	}
}

func getBoolProp(obj *ole.IDispatch, name string) (bool, bool) {
	v, err := oleutil.GetProperty(obj, name)
	if err != nil {
		return false, false
	}
	defer v.Clear()
	if v.VT == ole.VT_NULL || v.VT == ole.VT_EMPTY {
		return false, false
	}
	return v.Val != 0, true
}
