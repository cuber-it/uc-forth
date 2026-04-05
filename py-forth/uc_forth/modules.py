"""uc-forth module registry -- maps module names to their registration functions."""

from uc_forth.vm import VM
from uc_forth.http_primitives import register_http_primitives
from uc_forth.json_primitives import register_json_primitives
from uc_forth.inference import register_inference_primitives
from uc_forth.catalog_primitives import register_catalog_primitives
from uc_forth.string_extra_primitives import register_string_extra_primitives
from uc_forth.time_primitives import register_time_primitives
from uc_forth.env_primitives import register_env_primitives
from uc_forth.fs_extra_primitives import register_fs_extra_primitives


def register_modules(vm: VM) -> None:
    """Populate vm.modules with all available module loaders."""
    vm.modules["http"] = register_http_primitives
    vm.modules["json"] = register_json_primitives
    vm.modules["inference"] = register_inference_primitives
    vm.modules["catalog"] = register_catalog_primitives
    vm.modules["string-extra"] = register_string_extra_primitives
    vm.modules["time"] = register_time_primitives
    vm.modules["env"] = register_env_primitives
    vm.modules["fs-extra"] = register_fs_extra_primitives
