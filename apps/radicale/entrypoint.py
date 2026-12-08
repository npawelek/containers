import logging
import os
import sys
import threading

from radicale.__main__ import run

REQUEST_FORMAT = "%s request for %r%s received from %s%s%s%s"


class ProbeFilter(logging.Filter):
    def __init__(self, host_ip: str) -> None:
        super().__init__()
        self._host_ip = host_ip
        self._local = threading.local()

    def filter(self, record: logging.LogRecord) -> bool:
        if record.msg == REQUEST_FORMAT and isinstance(record.args, tuple) and len(record.args) == 7:
            remote_host, useragent = record.args[3], record.args[4]
            self._local.probe = remote_host == self._host_ip and str(useragent).startswith(" using 'kube-probe/")
            return not self._local.probe
        if getattr(self._local, "probe", False) and " response status for " in record.getMessage():
            self._local.probe = False
            return record.levelno > logging.INFO
        return True


if host_ip := os.environ.get("HOST_IP"):
    logging.getLogger("radicale").addFilter(ProbeFilter(host_ip))
sys.exit(run())
