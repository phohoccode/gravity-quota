param([Parameter(Mandatory)][int]$TargetPid)

$ErrorActionPreference = 'Stop'
if (-not [Environment]::Is64BitProcess) { throw 'Run this diagnostic from 64-bit PowerShell.' }

Add-Type -TypeDefinition @'
using System;
using System.Collections.Generic;
using System.ComponentModel;
using System.Runtime.InteropServices;

public static class GqHandleAudit
{
    const uint ProcessDuplicateHandle = 0x0040;
    const uint ProcessQueryLimitedInformation = 0x1000;
    const uint DuplicateSameAccess = 0x00000002;
    const int SystemExtendedHandleInformation = 64;
    const int ObjectTypeInformation = 2;

    [StructLayout(LayoutKind.Sequential)]
    struct UnicodeString { public ushort Length; public ushort MaximumLength; public IntPtr Buffer; }

    [DllImport("ntdll.dll")]
    static extern uint NtQuerySystemInformation(int informationClass, IntPtr information, uint informationLength, out uint returnLength);

    [DllImport("ntdll.dll")]
    static extern uint NtQueryObject(IntPtr handle, int informationClass, IntPtr information, uint informationLength, out uint returnLength);

    [DllImport("kernel32.dll", SetLastError = true)]
    static extern IntPtr OpenProcess(uint access, bool inheritHandle, int processId);

    [DllImport("kernel32.dll")]
    static extern IntPtr GetCurrentProcess();

    [DllImport("kernel32.dll", SetLastError = true)]
    static extern bool DuplicateHandle(IntPtr sourceProcess, IntPtr sourceHandle, IntPtr targetProcess, out IntPtr targetHandle,
        uint desiredAccess, bool inheritHandle, uint options);

    [DllImport("kernel32.dll")]
    static extern bool CloseHandle(IntPtr handle);

    public static SortedDictionary<string, int> GetCounts(int processId)
    {
        IntPtr process = OpenProcess(ProcessDuplicateHandle | ProcessQueryLimitedInformation, false, processId);
        if (process == IntPtr.Zero) throw new Win32Exception(Marshal.GetLastWin32Error());
        try
        {
            IntPtr snapshot = ReadHandleSnapshot();
            try
            {
                long count = Marshal.ReadInt64(snapshot, 0);
                long entryOffset = IntPtr.Size * 2L;
                const int entrySize = 40;
                var counts = new SortedDictionary<string, int>(StringComparer.Ordinal);
                for (long i = 0; i < count; i++)
                {
                    long offset = entryOffset + i * entrySize;
                    long owner = Marshal.ReadInt64(snapshot, checked((int)(offset + IntPtr.Size)));
                    if (owner != processId) continue;
                    long remoteHandle = Marshal.ReadInt64(snapshot, checked((int)(offset + IntPtr.Size * 2L)));
                    ushort typeIndex = unchecked((ushort)Marshal.ReadInt16(snapshot, checked((int)(offset + 30))));
                    IntPtr duplicate;
                    if (!DuplicateHandle(process, new IntPtr(remoteHandle), GetCurrentProcess(), out duplicate, 0, false, DuplicateSameAccess))
                    {
                        Count(counts, "type-" + typeIndex);
                        continue;
                    }
                    try { Count(counts, ReadTypeName(duplicate, typeIndex)); }
                    finally { CloseHandle(duplicate); }
                }
                return counts;
            }
            finally { Marshal.FreeHGlobal(snapshot); }
        }
        finally { CloseHandle(process); }
    }

    static IntPtr ReadHandleSnapshot()
    {
        int size = 1 << 20;
        while (size <= 128 << 20)
        {
            IntPtr buffer = Marshal.AllocHGlobal(size);
            uint returned;
            uint status = NtQuerySystemInformation(SystemExtendedHandleInformation, buffer, (uint)size, out returned);
            if (status == 0) return buffer;
            Marshal.FreeHGlobal(buffer);
            long next = Math.Max((long)size * 2, (long)returned + 65536);
            size = checked((int)next);
        }
        throw new InvalidOperationException("Windows handle snapshot exceeded 128 MiB.");
    }

    static string ReadTypeName(IntPtr handle, ushort typeIndex)
    {
        IntPtr buffer = Marshal.AllocHGlobal(2048);
        try
        {
            uint returned;
            uint status = NtQueryObject(handle, ObjectTypeInformation, buffer, 2048, out returned);
            if (status != 0) return "type-" + typeIndex;
            UnicodeString value = Marshal.PtrToStructure<UnicodeString>(buffer);
            if (value.Buffer == IntPtr.Zero || value.Length == 0 || (value.Length & 1) != 0) return "type-" + typeIndex;
            return Marshal.PtrToStringUni(value.Buffer, value.Length / 2);
        }
        finally { Marshal.FreeHGlobal(buffer); }
    }

    static void Count(SortedDictionary<string, int> counts, string name)
    {
        int current;
        counts.TryGetValue(name, out current);
        counts[name] = current + 1;
    }
}
'@

$counts = [GqHandleAudit]::GetCounts($TargetPid)
ConvertTo-Json -InputObject $counts -Compress
