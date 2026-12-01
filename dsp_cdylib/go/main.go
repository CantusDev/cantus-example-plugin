package main

/*
#include <stddef.h>
#include <stdint.h>

typedef struct CantusDspInstance CantusDspInstance;

typedef struct CantusDspVTable {
    uint32_t abi_version;
    const char* (*name)(void);
    CantusDspInstance* (*create)(const char* config_json);
    void (*process)(CantusDspInstance* inst, float* left, float* right, size_t len);
    void (*reset)(CantusDspInstance* inst);
    void (*destroy)(CantusDspInstance* inst);
} CantusDspVTable;

extern char* go_dsp_name(void);
extern CantusDspInstance* go_dsp_create(char* config_json);
extern void go_dsp_process(CantusDspInstance* inst, float* left, float* right, size_t len);
extern void go_dsp_reset(CantusDspInstance* inst);
extern void go_dsp_destroy(CantusDspInstance* inst);

static CantusDspVTable VTABLE = {
    1,
    (const char* (*)(void))go_dsp_name,
    (CantusDspInstance* (*)(const char*))go_dsp_create,
    go_dsp_process,
    go_dsp_reset,
    go_dsp_destroy,
};

static const CantusDspVTable* get_vtable(void) {
    return &VTABLE;
}
*/
import "C"

var pluginName = C.CString("example-dsp-go")

//export go_dsp_name
func go_dsp_name() *C.char {
	return pluginName
}

//export go_dsp_create
func go_dsp_create(_ *C.char) *C.CantusDspInstance {
	return nil
}

//export go_dsp_process
func go_dsp_process(inst *C.CantusDspInstance, left *C.float, right *C.float, length C.size_t) {}

//export go_dsp_reset
func go_dsp_reset(_ *C.CantusDspInstance) {}

//export go_dsp_destroy
func go_dsp_destroy(_ *C.CantusDspInstance) {}

//export cantus_dsp_plugin_v1
func cantus_dsp_plugin_v1() *C.CantusDspVTable {
	return C.get_vtable()
}

func main() {}
