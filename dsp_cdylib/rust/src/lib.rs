use std::ffi::{c_char, c_void};

#[repr(C)]
pub struct CantusDspVTable {
    pub abi_version: u32,
    pub name: extern "C" fn() -> *const c_char,
    pub create: extern "C" fn(*const c_char) -> *mut c_void,
    pub process: extern "C" fn(*mut c_void, *mut f32, *mut f32, usize),
    pub reset: extern "C" fn(*mut c_void),
    pub destroy: extern "C" fn(*mut c_void),
}

extern "C" fn plugin_name() -> *const c_char {
    c"example-dsp".as_ptr()
}

extern "C" fn plugin_create(_config_json: *const c_char) -> *mut c_void {
    std::ptr::null_mut()
}

extern "C" fn plugin_process(_inst: *mut c_void, _left: *mut f32, _right: *mut f32, _len: usize) {}

extern "C" fn plugin_reset(_inst: *mut c_void) {}

extern "C" fn plugin_destroy(_inst: *mut c_void) {}

static VTABLE: CantusDspVTable = CantusDspVTable {
    abi_version: 1,
    name: plugin_name,
    create: plugin_create,
    process: plugin_process,
    reset: plugin_reset,
    destroy: plugin_destroy,
};

#[unsafe(no_mangle)]
pub extern "C" fn cantus_dsp_plugin_v1() -> *const CantusDspVTable {
    &VTABLE
}
