"""Admission check for heavy NEXT lab commands. Nothing is reserved or removed."""
import os


def require_space():
    drive = '/mnt/c'
    try:
        os.stat(drive)  # ismount alone hides permission errors
    except FileNotFoundError:
        mounted = False
    else:
        mounted = os.path.ismount(drive)
    if not mounted:
        release = os.uname().release.lower()
        if 'microsoft' in release or 'wsl' in release:
            raise OSError('/mnt/c is not mounted')
        return
    usage = os.statvfs(drive)
    if usage.f_bavail * usage.f_frsize < 60_000_000_000:
        raise OSError('less than 60 GB free on /mnt/c')


if __name__ == '__main__':
    try:
        require_space()
    except OSError as error:
        raise SystemExit(str(error)) from None
