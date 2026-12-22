"""Private Java fixture templates. Cache data is never executed or used as a path."""
from contextlib import contextmanager
import fcntl
import hashlib
import json
import os
from pathlib import Path
import stat


class FixtureError(Exception):
    """An unsafe destination, dependency or template."""


@contextmanager
def directory(path):
    """Hold a directory reached without following links, including in its ancestors."""
    flags = os.O_RDONLY | os.O_DIRECTORY | os.O_NOFOLLOW
    fd = os.open('/', flags)
    try:
        for part in Path(os.path.abspath(path)).parts[1:]:
            child = os.open(part, flags, dir_fd=fd)
            os.close(fd)
            fd = child
        yield fd
    finally:
        os.close(fd)


@contextmanager
def regular(parent, name):
    info = os.stat(name, dir_fd=parent, follow_symlinks=False)
    if not stat.S_ISREG(info.st_mode):
        raise FixtureError(f'{name}: expected a regular file')
    flags = os.O_RDONLY | os.O_NOFOLLOW | os.O_NONBLOCK
    with os.fdopen(os.open(name, flags, dir_fd=parent), 'rb') as src:
        if not os.path.samestat(info, os.fstat(src.fileno())):
            raise FixtureError(f'{name}: file changed while opening')
        yield src


def toolchain(jdk):
    """Launcher hashes alone can survive an in-place JDK upgrade. Include the Java 8 libraries."""
    root = Path(jdk)
    result = {}
    try:
        with directory(root / 'bin') as parent:
            java = 'bin/java'
            if stat.S_ISLNK(os.stat('java', dir_fd=parent, follow_symlinks=False).st_mode):
                # Debian's JDK 8 bin/java is exactly this link. Open the known target directly.
                if os.readlink('java', dir_fd=parent) != '../jre/bin/java':
                    raise FixtureError(f'unexpected Java link at {jdk}')
                java = 'jre/bin/java'
        for name in (java, 'bin/javac', 'release', 'lib/tools.jar', 'jre/lib/rt.jar', 'jre/lib/amd64/server/libjvm.so'):
            path = root / name
            try:
                with directory(path.parent) as parent, regular(parent, path.name) as src:
                    if name in (java, 'bin/javac') and not os.access(path.name, os.X_OK, dir_fd=parent, follow_symlinks=False):
                        raise FixtureError(f'no Java 8 at {jdk}')
                    result[name] = hashlib.file_digest(src, 'sha256').hexdigest()
            except FileNotFoundError:
                if name in (java, 'bin/javac'):
                    raise
    except (FileNotFoundError, NotADirectoryError):
        raise FixtureError(f'no Java 8 at {jdk}') from None
    return result


LIMIT = 1024 * 1024  # Only generated source, stub, jar and compile provenance. Never the Gradle jars.


def load(parent, key, paths):
    with regular(parent, key) as src:
        info = os.fstat(src.fileno())
        if info.st_uid != os.getuid() or info.st_nlink != 1 or stat.S_IMODE(info.st_mode) != 0o400:
            raise FixtureError('unsafe Java fixture template')
        data = src.read(LIMIT + 1)
    digest, body = data[:32], data[32:]
    if len(data) > LIMIT or digest != hashlib.sha256(key.encode() + body).digest():
        raise FixtureError('corrupt Java fixture template')
    try:
        values = json.loads(body)
        if not isinstance(values, list) or len(values) != len(paths):
            raise ValueError
        return [bytes.fromhex(v) for v in values]
    except (TypeError, ValueError, RecursionError) as e:
        raise FixtureError('invalid Java fixture template') from e


def template(lab, identity, paths, build):
    """Under a private directory lock, return verified bytes or build once in the caller's fresh run."""
    key = hashlib.sha256(json.dumps(identity, sort_keys=True).encode()).hexdigest()
    cache = lab / '.java-fixture-cache'
    try:
        with directory(lab) as parent:
            try:
                os.mkdir(cache.name, mode=0o700, dir_fd=parent)
            except FileExistsError:
                pass
        with directory(cache) as fd:
            info = os.fstat(fd)
            if info.st_uid != os.getuid() or stat.S_IMODE(info.st_mode) != 0o700:
                raise FixtureError(f'{cache}: expected a private cache directory')
            fcntl.flock(fd, fcntl.LOCK_EX)
            try:
                return load(fd, key, paths)
            except FileNotFoundError:
                pass
            values = build()
            body = json.dumps([v.hex() for v in values]).encode()
            data = hashlib.sha256(key.encode() + body).digest() + body
            if len(data) > LIMIT:
                raise FixtureError('oversized Java fixture template')
            # Stay relative to the locked directory, even if its pathname changes during javac.
            name = '.stage-' + os.urandom(16).hex()
            tmp = os.open(name, os.O_CREAT | os.O_EXCL | os.O_WRONLY, 0o400, dir_fd=fd)
            try:
                with os.fdopen(tmp, 'wb') as stage:
                    stage.write(data)
                # One step: a run killed here never leaves a template with a second link, which load() refuses.
                os.rename(name, key, src_dir_fd=fd, dst_dir_fd=fd)
            except BaseException:
                os.unlink(name, dir_fd=fd)  # Only our own exclusive staging name.
                raise
            return None
    except OSError as e:
        raise FixtureError(f'Java fixture cache: {e}') from e
