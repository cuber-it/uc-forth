package forth

// RegisterModules populates the module registry for on-demand loading via REQUIRE
func RegisterModules(vm *VM) {
	vm.Modules["http"] = RegisterHTTPPrimitives
	vm.Modules["json"] = RegisterJSONPrimitives
	vm.Modules["inference"] = RegisterInferencePrimitives
	vm.Modules["catalog"] = RegisterCatalogPrimitives
	vm.Modules["string-extra"] = RegisterStringExtraPrimitives
	vm.Modules["time"] = RegisterTimePrimitives
	vm.Modules["env"] = RegisterEnvPrimitives
	vm.Modules["fs-extra"] = RegisterFSExtraPrimitives
}
