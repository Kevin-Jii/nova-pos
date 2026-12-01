export namespace main {
	
	export class AdminDepartmentDTO {
	    id: string;
	    parentId?: string;
	    code: string;
	    name: string;
	    sortOrder: number;
	    status: number;
	    remark?: string;
	    children: AdminDepartmentDTO[];
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new AdminDepartmentDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.parentId = source["parentId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.sortOrder = source["sortOrder"];
	        this.status = source["status"];
	        this.remark = source["remark"];
	        this.children = this.convertValues(source["children"], AdminDepartmentDTO);
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AdminDepartmentListDTO {
	    items: AdminDepartmentDTO[];
	
	    static createFrom(source: any = {}) {
	        return new AdminDepartmentListDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], AdminDepartmentDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}

	export class AdminDictionaryTypeDTO {
	    id: string;
	    code: string;
	    name: string;
	    sortOrder: number;
	    status: number;
	    remark?: string;
	    itemCount: number;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new AdminDictionaryTypeDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.sortOrder = source["sortOrder"];
	        this.status = source["status"];
	        this.remark = source["remark"];
	        this.itemCount = source["itemCount"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AdminDictionaryTypePageDTO {
	    items: AdminDictionaryTypeDTO[];
	    page: number;
	    pageSize: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new AdminDictionaryTypePageDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], AdminDictionaryTypeDTO);
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.total = source["total"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CreateAdminDictionaryTypeInput {
	    code: string;
	    name: string;
	    sortOrder: number;
	    remark: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateAdminDictionaryTypeInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	        this.sortOrder = source["sortOrder"];
	        this.remark = source["remark"];
	    }
	}
	export class UpdateAdminDictionaryTypeInput {
	    name: string;
	    sortOrder: number;
	    remark: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateAdminDictionaryTypeInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.sortOrder = source["sortOrder"];
	        this.remark = source["remark"];
	    }
	}
	export class ListAdminDictionaryTypesInput {
	    keyword: string;
	    status: number;
	    page: number;
	    pageSize: number;
	
	    static createFrom(source: any = {}) {
	        return new ListAdminDictionaryTypesInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.keyword = source["keyword"];
	        this.status = source["status"];
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	    }
	}
	export class AdminDictionaryItemDTO {
	    id: string;
	    typeId: string;
	    code: string;
	    name: string;
	    value?: string;
	    sortOrder: number;
	    status: number;
	    remark?: string;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new AdminDictionaryItemDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.typeId = source["typeId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.value = source["value"];
	        this.sortOrder = source["sortOrder"];
	        this.status = source["status"];
	        this.remark = source["remark"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AdminDictionaryItemPageDTO {
	    items: AdminDictionaryItemDTO[];
	    page: number;
	    pageSize: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new AdminDictionaryItemPageDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], AdminDictionaryItemDTO);
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.total = source["total"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CreateAdminDictionaryItemInput {
	    code: string;
	    name: string;
	    value: string;
	    sortOrder: number;
	    remark: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateAdminDictionaryItemInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	        this.value = source["value"];
	        this.sortOrder = source["sortOrder"];
	        this.remark = source["remark"];
	    }
	}
	export class UpdateAdminDictionaryItemInput {
	    name: string;
	    value: string;
	    sortOrder: number;
	    remark: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateAdminDictionaryItemInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.value = source["value"];
	        this.sortOrder = source["sortOrder"];
	        this.remark = source["remark"];
	    }
	}
	export class ListAdminDictionaryItemsInput {
	    keyword: string;
	    status: number;
	    page: number;
	    pageSize: number;
	
	    static createFrom(source: any = {}) {
	        return new ListAdminDictionaryItemsInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.keyword = source["keyword"];
	        this.status = source["status"];
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	    }
	}
	export class DictionaryLookupDTO {
	    type: AdminDictionaryTypeDTO;
	    items: AdminDictionaryItemDTO[];
	
	    static createFrom(source: any = {}) {
	        return new DictionaryLookupDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.type = this.convertValues(source["type"], AdminDictionaryTypeDTO);
	        this.items = this.convertValues(source["items"], AdminDictionaryItemDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DictionaryLookupMapDTO {
	    items: {[key: string]: DictionaryLookupDTO};
	
	    static createFrom(source: any = {}) {
	        return new DictionaryLookupMapDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], DictionaryLookupDTO, true);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AdminMenuDTO {
	    id: string;
	    parentId?: string;
	    code: string;
	    name: string;
	    route?: string;
	    icon?: string;
	    permissionCode?: string;
	    type: string;
	    sortOrder: number;
	    visible: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AdminMenuDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.parentId = source["parentId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.route = source["route"];
	        this.icon = source["icon"];
	        this.permissionCode = source["permissionCode"];
	        this.type = source["type"];
	        this.sortOrder = source["sortOrder"];
	        this.visible = source["visible"];
	    }
	}
	export class AdminPermissionDTO {
	    id: string;
	    code: string;
	    name: string;
	    module: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new AdminPermissionDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.module = source["module"];
	        this.description = source["description"];
	    }
	}
	export class AdminPermissionModuleDTO {
	    module: string;
	    name: string;
	    permissions: AdminPermissionDTO[];
	
	    static createFrom(source: any = {}) {
	        return new AdminPermissionModuleDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.module = source["module"];
	        this.name = source["name"];
	        this.permissions = this.convertValues(source["permissions"], AdminPermissionDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AdminPermissionTreeDTO {
	    modules: AdminPermissionModuleDTO[];
	    menus: AdminMenuDTO[];
	
	    static createFrom(source: any = {}) {
	        return new AdminPermissionTreeDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.modules = this.convertValues(source["modules"], AdminPermissionModuleDTO);
	        this.menus = this.convertValues(source["menus"], AdminMenuDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AdminRoleDTO {
	    id: string;
	    code: string;
	    name: string;
	    dataScope: string;
	    builtIn: boolean;
	    status: number;
	
	    static createFrom(source: any = {}) {
	        return new AdminRoleDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.dataScope = source["dataScope"];
	        this.builtIn = source["builtIn"];
	        this.status = source["status"];
	    }
	}
	export class AdminRoleDetailDTO {
	    id: string;
	    code: string;
	    name: string;
	    dataScope: string;
	    builtIn: boolean;
	    status: number;
	    permissions: AdminPermissionDTO[];
	    menus: AdminMenuDTO[];
	    memberCount: number;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new AdminRoleDetailDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.dataScope = source["dataScope"];
	        this.builtIn = source["builtIn"];
	        this.status = source["status"];
	        this.permissions = this.convertValues(source["permissions"], AdminPermissionDTO);
	        this.menus = this.convertValues(source["menus"], AdminMenuDTO);
	        this.memberCount = source["memberCount"];
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AdminRoleMemberDTO {
	    id: string;
	    username: string;
	    displayName: string;
	    phone?: string;
	    status: number;
	    // Go type: time
	    lastLoginAt?: any;
	    // Go type: time
	    createdAt: any;
	
	    static createFrom(source: any = {}) {
	        return new AdminRoleMemberDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.username = source["username"];
	        this.displayName = source["displayName"];
	        this.phone = source["phone"];
	        this.status = source["status"];
	        this.lastLoginAt = this.convertValues(source["lastLoginAt"], null);
	        this.createdAt = this.convertValues(source["createdAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AdminRoleMemberPageDTO {
	    items: AdminRoleMemberDTO[];
	    page: number;
	    pageSize: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new AdminRoleMemberPageDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], AdminRoleMemberDTO);
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.total = source["total"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AdminRolePageDTO {
	    items: AdminRoleDetailDTO[];
	    page: number;
	    pageSize: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new AdminRolePageDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], AdminRoleDetailDTO);
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.total = source["total"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AdminStoreDTO {
	    id: string;
	    code: string;
	    name: string;
	    status: number;
	
	    static createFrom(source: any = {}) {
	        return new AdminStoreDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.status = source["status"];
	    }
	}
	export class AdminUserDTO {
	    id: string;
	    username: string;
	    displayName: string;
	    phone?: string;
	    status: number;
	    departmentId?: string;
	    departmentName?: string;
	    roles: AdminRoleDTO[];
	    stores: AdminStoreDTO[];
	    // Go type: time
	    lastLoginAt?: any;
	    // Go type: time
	    createdAt: any;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new AdminUserDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.username = source["username"];
	        this.displayName = source["displayName"];
	        this.phone = source["phone"];
	        this.status = source["status"];
	        this.departmentId = source["departmentId"];
	        this.departmentName = source["departmentName"];
	        this.roles = this.convertValues(source["roles"], AdminRoleDTO);
	        this.stores = this.convertValues(source["stores"], AdminStoreDTO);
	        this.lastLoginAt = this.convertValues(source["lastLoginAt"], null);
	        this.createdAt = this.convertValues(source["createdAt"], null);
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AdminUserPageDTO {
	    items: AdminUserDTO[];
	    page: number;
	    pageSize: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new AdminUserPageDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], AdminUserDTO);
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.total = source["total"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class AuthMenuNode {
	    code: string;
	    name: string;
	    route?: string;
	    icon?: string;
	    type: string;
	    children?: AuthMenuNode[];
	
	    static createFrom(source: any = {}) {
	        return new AuthMenuNode(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	        this.route = source["route"];
	        this.icon = source["icon"];
	        this.type = source["type"];
	        this.children = this.convertValues(source["children"], AuthMenuNode);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CashDrawerDTO {
	    id: string;
	    storeId: string;
	    code: string;
	    name: string;
	    deviceId: string;
	    isDefault: boolean;
	    status: number;
	
	    static createFrom(source: any = {}) {
	        return new CashDrawerDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.storeId = source["storeId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.deviceId = source["deviceId"];
	        this.isDefault = source["isDefault"];
	        this.status = source["status"];
	    }
	}
	export class CashMovementDTO {
	    id: string;
	    tenantId?: string;
	    storeId?: string;
	    shiftId: string;
	    sequenceNo: number;
	    movementType: string;
	    amount: number;
	    paymentTransactionId?: string;
	    refundTransactionId?: string;
	    reason: string;
	    actorUserId?: string;
	    platformActorId?: string;
	    requestId?: string;
	    // Go type: time
	    occurredAt: any;
	
	    static createFrom(source: any = {}) {
	        return new CashMovementDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.tenantId = source["tenantId"];
	        this.storeId = source["storeId"];
	        this.shiftId = source["shiftId"];
	        this.sequenceNo = source["sequenceNo"];
	        this.movementType = source["movementType"];
	        this.amount = source["amount"];
	        this.paymentTransactionId = source["paymentTransactionId"];
	        this.refundTransactionId = source["refundTransactionId"];
	        this.reason = source["reason"];
	        this.actorUserId = source["actorUserId"];
	        this.platformActorId = source["platformActorId"];
	        this.requestId = source["requestId"];
	        this.occurredAt = this.convertValues(source["occurredAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ShiftDTO {
	    id: string;
	    tenantId?: string;
	    storeId: string;
	    drawerId: string;
	    shiftNo: string;
	    status: string;
	    openedBy?: string;
	    platformOpenedBy?: string;
	    // Go type: time
	    openedAt: any;
	    openingFloatAmount: number;
	    closedBy?: string;
	    platformClosedBy?: string;
	    // Go type: time
	    closedAt?: any;
	    expectedCashAmount?: number;
	    actualCashAmount?: number;
	    varianceAmount?: number;
	    note?: string;
	
	    static createFrom(source: any = {}) {
	        return new ShiftDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.tenantId = source["tenantId"];
	        this.storeId = source["storeId"];
	        this.drawerId = source["drawerId"];
	        this.shiftNo = source["shiftNo"];
	        this.status = source["status"];
	        this.openedBy = source["openedBy"];
	        this.platformOpenedBy = source["platformOpenedBy"];
	        this.openedAt = this.convertValues(source["openedAt"], null);
	        this.openingFloatAmount = source["openingFloatAmount"];
	        this.closedBy = source["closedBy"];
	        this.platformClosedBy = source["platformClosedBy"];
	        this.closedAt = this.convertValues(source["closedAt"], null);
	        this.expectedCashAmount = source["expectedCashAmount"];
	        this.actualCashAmount = source["actualCashAmount"];
	        this.varianceAmount = source["varianceAmount"];
	        this.note = source["note"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MenuPublicationDTO {
	    id: string;
	    storeId: string;
	    version: number;
	    snapshot: any;
	    snapshotSha256: string;
	    publishedAt: string;
	
	    static createFrom(source: any = {}) {
	        return new MenuPublicationDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.storeId = source["storeId"];
	        this.version = source["version"];
	        this.snapshot = source["snapshot"];
	        this.snapshotSha256 = source["snapshotSha256"];
	        this.publishedAt = source["publishedAt"];
	    }
	}
	export class MeDTO {
	    tenantId: string;
	    userId: string;
	    storeId?: string;
	    username: string;
	    displayName: string;
	    dataScope: string;
	
	    static createFrom(source: any = {}) {
	        return new MeDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tenantId = source["tenantId"];
	        this.userId = source["userId"];
	        this.storeId = source["storeId"];
	        this.username = source["username"];
	        this.displayName = source["displayName"];
	        this.dataScope = source["dataScope"];
	    }
	}
	export class CashierDataDTO {
	    me: MeDTO;
	    permissions: string[];
	    menu: MenuPublicationDTO;
	    cashDrawers: CashDrawerDTO[];
	    currentShift?: ShiftDTO;
	
	    static createFrom(source: any = {}) {
	        return new CashierDataDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.me = this.convertValues(source["me"], MeDTO);
	        this.permissions = source["permissions"];
	        this.menu = this.convertValues(source["menu"], MenuPublicationDTO);
	        this.cashDrawers = this.convertValues(source["cashDrawers"], CashDrawerDTO);
	        this.currentShift = this.convertValues(source["currentShift"], ShiftDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CatalogCategoryDTO {
	    id: string;
	    parentId?: string;
	    code: string;
	    name: string;
	    description: string;
	    sortOrder: number;
	    status: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogCategoryDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.parentId = source["parentId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.sortOrder = source["sortOrder"];
	        this.status = source["status"];
	    }
	}
	export class CatalogCategoryInput {
	    parentId?: string;
	    code: string;
	    name: string;
	    description: string;
	    sortOrder: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogCategoryInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.parentId = source["parentId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.sortOrder = source["sortOrder"];
	    }
	}
	export class CatalogCategoryPageDTO {
	    items: CatalogCategoryDTO[];
	    page: number;
	    pageSize: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogCategoryPageDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], CatalogCategoryDTO);
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.total = source["total"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CatalogComboOptionDTO {
	    id: string;
	    comboGroupId: string;
	    skuId: string;
	    priceDeltaAmount: number;
	    isDefault: boolean;
	    sortOrder: number;
	    status: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogComboOptionDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.comboGroupId = source["comboGroupId"];
	        this.skuId = source["skuId"];
	        this.priceDeltaAmount = source["priceDeltaAmount"];
	        this.isDefault = source["isDefault"];
	        this.sortOrder = source["sortOrder"];
	        this.status = source["status"];
	    }
	}
	export class CatalogComboGroupDTO {
	    id: string;
	    comboId: string;
	    name: string;
	    minSelect: number;
	    maxSelect: number;
	    sortOrder: number;
	    options?: CatalogComboOptionDTO[];
	
	    static createFrom(source: any = {}) {
	        return new CatalogComboGroupDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.comboId = source["comboId"];
	        this.name = source["name"];
	        this.minSelect = source["minSelect"];
	        this.maxSelect = source["maxSelect"];
	        this.sortOrder = source["sortOrder"];
	        this.options = this.convertValues(source["options"], CatalogComboOptionDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CatalogComboDTO {
	    id: string;
	    productId: string;
	    code: string;
	    name: string;
	    status: number;
	    groups?: CatalogComboGroupDTO[];
	
	    static createFrom(source: any = {}) {
	        return new CatalogComboDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.productId = source["productId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.status = source["status"];
	        this.groups = this.convertValues(source["groups"], CatalogComboGroupDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class CatalogComboGroupInput {
	    name: string;
	    minSelect: number;
	    maxSelect: number;
	    sortOrder: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogComboGroupInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.minSelect = source["minSelect"];
	        this.maxSelect = source["maxSelect"];
	        this.sortOrder = source["sortOrder"];
	    }
	}
	export class CatalogComboInput {
	    productId?: string;
	    code: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new CatalogComboInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.productId = source["productId"];
	        this.code = source["code"];
	        this.name = source["name"];
	    }
	}
	
	export class CatalogComboOptionInput {
	    skuId: string;
	    priceDeltaAmount: number;
	    isDefault: boolean;
	    sortOrder: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogComboOptionInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.skuId = source["skuId"];
	        this.priceDeltaAmount = source["priceDeltaAmount"];
	        this.isDefault = source["isDefault"];
	        this.sortOrder = source["sortOrder"];
	    }
	}
	export class CatalogComboPageDTO {
	    items: CatalogComboDTO[];
	    page: number;
	    pageSize: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogComboPageDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], CatalogComboDTO);
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.total = source["total"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CatalogListInput {
	    categoryId?: string;
	    keyword: string;
	    status: number;
	    page: number;
	    pageSize: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogListInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.categoryId = source["categoryId"];
	        this.keyword = source["keyword"];
	        this.status = source["status"];
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	    }
	}
	export class CatalogModifierDTO {
	    id: string;
	    modifierGroupId: string;
	    code: string;
	    name: string;
	    priceAmount: number;
	    sortOrder: number;
	    status: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogModifierDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.modifierGroupId = source["modifierGroupId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.priceAmount = source["priceAmount"];
	        this.sortOrder = source["sortOrder"];
	        this.status = source["status"];
	    }
	}
	export class CatalogModifierGroupDTO {
	    id: string;
	    code: string;
	    name: string;
	    minSelect: number;
	    maxSelect: number;
	    allowRepeat: boolean;
	    sortOrder: number;
	    status: number;
	    modifiers?: CatalogModifierDTO[];
	
	    static createFrom(source: any = {}) {
	        return new CatalogModifierGroupDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.minSelect = source["minSelect"];
	        this.maxSelect = source["maxSelect"];
	        this.allowRepeat = source["allowRepeat"];
	        this.sortOrder = source["sortOrder"];
	        this.status = source["status"];
	        this.modifiers = this.convertValues(source["modifiers"], CatalogModifierDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CatalogModifierGroupInput {
	    code: string;
	    name: string;
	    minSelect: number;
	    maxSelect: number;
	    allowRepeat: boolean;
	    sortOrder: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogModifierGroupInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	        this.minSelect = source["minSelect"];
	        this.maxSelect = source["maxSelect"];
	        this.allowRepeat = source["allowRepeat"];
	        this.sortOrder = source["sortOrder"];
	    }
	}
	export class CatalogModifierGroupPageDTO {
	    items: CatalogModifierGroupDTO[];
	    page: number;
	    pageSize: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogModifierGroupPageDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], CatalogModifierGroupDTO);
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.total = source["total"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CatalogModifierInput {
	    modifierGroupId?: string;
	    code: string;
	    name: string;
	    priceAmount: number;
	    sortOrder: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogModifierInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.modifierGroupId = source["modifierGroupId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.priceAmount = source["priceAmount"];
	        this.sortOrder = source["sortOrder"];
	    }
	}
	export class CatalogProductDTO {
	    id: string;
	    categoryId: string;
	    code: string;
	    name: string;
	    description: string;
	    imageUrl: string;
	    productType: string;
	    sortOrder: number;
	    status: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogProductDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.categoryId = source["categoryId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.imageUrl = source["imageUrl"];
	        this.productType = source["productType"];
	        this.sortOrder = source["sortOrder"];
	        this.status = source["status"];
	    }
	}
	export class CatalogProductModifierGroupDetailDTO {
	    productId: string;
	    modifierGroupId: string;
	    minSelect?: number;
	    maxSelect?: number;
	    sortOrder: number;
	    group: CatalogModifierGroupDTO;
	    modifiers: CatalogModifierDTO[];
	
	    static createFrom(source: any = {}) {
	        return new CatalogProductModifierGroupDetailDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.productId = source["productId"];
	        this.modifierGroupId = source["modifierGroupId"];
	        this.minSelect = source["minSelect"];
	        this.maxSelect = source["maxSelect"];
	        this.sortOrder = source["sortOrder"];
	        this.group = this.convertValues(source["group"], CatalogModifierGroupDTO);
	        this.modifiers = this.convertValues(source["modifiers"], CatalogModifierDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CatalogSpecValueDTO {
	    id: string;
	    specGroupId: string;
	    code: string;
	    name: string;
	    sortOrder: number;
	    status: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogSpecValueDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.specGroupId = source["specGroupId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.sortOrder = source["sortOrder"];
	        this.status = source["status"];
	    }
	}
	export class CatalogSpecGroupDTO {
	    id: string;
	    code: string;
	    name: string;
	    selectionMode: string;
	    minSelect: number;
	    maxSelect: number;
	    sortOrder: number;
	    status: number;
	    values?: CatalogSpecValueDTO[];
	
	    static createFrom(source: any = {}) {
	        return new CatalogSpecGroupDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.selectionMode = source["selectionMode"];
	        this.minSelect = source["minSelect"];
	        this.maxSelect = source["maxSelect"];
	        this.sortOrder = source["sortOrder"];
	        this.status = source["status"];
	        this.values = this.convertValues(source["values"], CatalogSpecValueDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CatalogProductSpecGroupDetailDTO {
	    productId: string;
	    specGroupId: string;
	    sortOrder: number;
	    group: CatalogSpecGroupDTO;
	    values: CatalogSpecValueDTO[];
	
	    static createFrom(source: any = {}) {
	        return new CatalogProductSpecGroupDetailDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.productId = source["productId"];
	        this.specGroupId = source["specGroupId"];
	        this.sortOrder = source["sortOrder"];
	        this.group = this.convertValues(source["group"], CatalogSpecGroupDTO);
	        this.values = this.convertValues(source["values"], CatalogSpecValueDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class StoreSKUOverrideDTO {
	    storeId: string;
	    skuId: string;
	    priceAmount?: number;
	    isAvailable?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StoreSKUOverrideDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.storeId = source["storeId"];
	        this.skuId = source["skuId"];
	        this.priceAmount = source["priceAmount"];
	        this.isAvailable = source["isAvailable"];
	    }
	}
	export class CatalogSKUDTO {
	    id: string;
	    productId: string;
	    code: string;
	    name: string;
	    barcode?: string;
	    priceAmount: number;
	    costAmount?: number;
	    isDefault: boolean;
	    sortOrder: number;
	    status: number;
	    storeOverride?: StoreSKUOverrideDTO;
	
	    static createFrom(source: any = {}) {
	        return new CatalogSKUDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.productId = source["productId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.barcode = source["barcode"];
	        this.priceAmount = source["priceAmount"];
	        this.costAmount = source["costAmount"];
	        this.isDefault = source["isDefault"];
	        this.sortOrder = source["sortOrder"];
	        this.status = source["status"];
	        this.storeOverride = this.convertValues(source["storeOverride"], StoreSKUOverrideDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CatalogProductDetailDTO {
	    id: string;
	    categoryId: string;
	    code: string;
	    name: string;
	    description: string;
	    imageUrl: string;
	    productType: string;
	    sortOrder: number;
	    status: number;
	    skus: CatalogSKUDTO[];
	    specGroups: CatalogProductSpecGroupDetailDTO[];
	    modifierGroups: CatalogProductModifierGroupDetailDTO[];
	    combo?: CatalogComboDTO;
	
	    static createFrom(source: any = {}) {
	        return new CatalogProductDetailDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.categoryId = source["categoryId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.imageUrl = source["imageUrl"];
	        this.productType = source["productType"];
	        this.sortOrder = source["sortOrder"];
	        this.status = source["status"];
	        this.skus = this.convertValues(source["skus"], CatalogSKUDTO);
	        this.specGroups = this.convertValues(source["specGroups"], CatalogProductSpecGroupDetailDTO);
	        this.modifierGroups = this.convertValues(source["modifierGroups"], CatalogProductModifierGroupDetailDTO);
	        this.combo = this.convertValues(source["combo"], CatalogComboDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class CatalogProductInput {
	    categoryId: string;
	    code: string;
	    name: string;
	    description: string;
	    imageUrl?: string;
	    productType?: string;
	    sortOrder: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogProductInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.categoryId = source["categoryId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.imageUrl = source["imageUrl"];
	        this.productType = source["productType"];
	        this.sortOrder = source["sortOrder"];
	    }
	}
	export class CatalogProductListItemDTO {
	    id: string;
	    categoryId: string;
	    code: string;
	    name: string;
	    description: string;
	    imageUrl: string;
	    productType: string;
	    sortOrder: number;
	    status: number;
	    skus: CatalogSKUDTO[];
	
	    static createFrom(source: any = {}) {
	        return new CatalogProductListItemDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.categoryId = source["categoryId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.description = source["description"];
	        this.imageUrl = source["imageUrl"];
	        this.productType = source["productType"];
	        this.sortOrder = source["sortOrder"];
	        this.status = source["status"];
	        this.skus = this.convertValues(source["skus"], CatalogSKUDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class CatalogProductPageDTO {
	    items: CatalogProductListItemDTO[];
	    page: number;
	    pageSize: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogProductPageDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], CatalogProductListItemDTO);
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.total = source["total"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class CatalogSKUInput {
	    productId?: string;
	    code: string;
	    name: string;
	    barcode?: string;
	    priceAmount: number;
	    costAmount?: number;
	    isDefault: boolean;
	    sortOrder: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogSKUInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.productId = source["productId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.barcode = source["barcode"];
	        this.priceAmount = source["priceAmount"];
	        this.costAmount = source["costAmount"];
	        this.isDefault = source["isDefault"];
	        this.sortOrder = source["sortOrder"];
	    }
	}
	
	export class CatalogSpecGroupInput {
	    code: string;
	    name: string;
	    selectionMode?: string;
	    minSelect: number;
	    maxSelect: number;
	    sortOrder: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogSpecGroupInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	        this.selectionMode = source["selectionMode"];
	        this.minSelect = source["minSelect"];
	        this.maxSelect = source["maxSelect"];
	        this.sortOrder = source["sortOrder"];
	    }
	}
	export class CatalogSpecGroupPageDTO {
	    items: CatalogSpecGroupDTO[];
	    page: number;
	    pageSize: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogSpecGroupPageDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], CatalogSpecGroupDTO);
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.total = source["total"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class CatalogSpecValueInput {
	    specGroupId?: string;
	    code: string;
	    name: string;
	    sortOrder: number;
	
	    static createFrom(source: any = {}) {
	        return new CatalogSpecValueInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.specGroupId = source["specGroupId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.sortOrder = source["sortOrder"];
	    }
	}
	export class CloseShiftInput {
	    actualCashAmount: number;
	    note?: string;
	
	    static createFrom(source: any = {}) {
	        return new CloseShiftInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.actualCashAmount = source["actualCashAmount"];
	        this.note = source["note"];
	    }
	}
	export class CreateAdminDepartmentInput {
	    name: string;
	    parentId: string;
	    sortOrder: number;
	    remark: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateAdminDepartmentInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.parentId = source["parentId"];
	        this.sortOrder = source["sortOrder"];
	        this.remark = source["remark"];
	    }
	}
	export class CreateAdminRoleInput {
	    code: string;
	    name: string;
	    dataScope: string;
	    permissionIds: string[];
	    menuIds: string[];
	
	    static createFrom(source: any = {}) {
	        return new CreateAdminRoleInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	        this.dataScope = source["dataScope"];
	        this.permissionIds = source["permissionIds"];
	        this.menuIds = source["menuIds"];
	    }
	}
	export class CreateAdminUserInput {
	    username: string;
	    displayName: string;
	    phone: string;
	    password: string;
	    roleIds: string[];
	    storeIds: string[];
	    departmentId: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateAdminUserInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.username = source["username"];
	        this.displayName = source["displayName"];
	        this.phone = source["phone"];
	        this.password = source["password"];
	        this.roleIds = source["roleIds"];
	        this.storeIds = source["storeIds"];
	        this.departmentId = source["departmentId"];
	    }
	}
	export class CreateCashDrawerInput {
	    name: string;
	    deviceId?: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateCashDrawerInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.deviceId = source["deviceId"];
	    }
	}
	export class CreateDiningAreaInput {
	    code: string;
	    name: string;
	    sortOrder: number;
	
	    static createFrom(source: any = {}) {
	        return new CreateDiningAreaInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.code = source["code"];
	        this.name = source["name"];
	        this.sortOrder = source["sortOrder"];
	    }
	}
	export class CreateDiningTableInput {
	    areaId?: string;
	    code?: string;
	    name?: string;
	    kind?: string;
	    capacity: number;
	    sortOrder?: number;
	
	    static createFrom(source: any = {}) {
	        return new CreateDiningTableInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.areaId = source["areaId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.kind = source["kind"];
	        this.capacity = source["capacity"];
	        this.sortOrder = source["sortOrder"];
	    }
	}
	export class CreatePlatformMenuInput {
	    name: string;
	    route?: string;
	    icon?: string;
	    parentId?: string;
	    menuType: string;
	    sortOrder: number;
	    visible: boolean;
	    permissionCode?: string;
	    audience: string;
	
	    static createFrom(source: any = {}) {
	        return new CreatePlatformMenuInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.route = source["route"];
	        this.icon = source["icon"];
	        this.parentId = source["parentId"];
	        this.menuType = source["menuType"];
	        this.sortOrder = source["sortOrder"];
	        this.visible = source["visible"];
	        this.permissionCode = source["permissionCode"];
	        this.audience = source["audience"];
	    }
	}
	export class CreateRestaurantStoreInput {
	    name: string;
	    businessDayCutoff?: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateRestaurantStoreInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.businessDayCutoff = source["businessDayCutoff"];
	    }
	}
	export class CreateRestaurantInput {
	    name: string;
	    store: CreateRestaurantStoreInput;
	
	    static createFrom(source: any = {}) {
	        return new CreateRestaurantInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.store = this.convertValues(source["store"], CreateRestaurantStoreInput);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class CreateShiftCashMovementInput {
	    movementType: string;
	    amount: number;
	    reason: string;
	
	    static createFrom(source: any = {}) {
	        return new CreateShiftCashMovementInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.movementType = source["movementType"];
	        this.amount = source["amount"];
	        this.reason = source["reason"];
	    }
	}
	export class DiningAreaDTO {
	    id: string;
	    code: string;
	    name: string;
	    sortOrder: number;
	    status: number;
	
	    static createFrom(source: any = {}) {
	        return new DiningAreaDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.sortOrder = source["sortOrder"];
	        this.status = source["status"];
	    }
	}
	export class DiningAreaListDTO {
	    items: DiningAreaDTO[];
	
	    static createFrom(source: any = {}) {
	        return new DiningAreaListDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], DiningAreaDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DiningSessionDTO {
	    id: string;
	    tableId: string;
	    guestCount: number;
	    serviceMode: string;
	    status: string;
	    openedAt: string;
	    note: string;
	    cookingOrderCount: number;
	    readyOrderCount: number;
	    activeOrderId?: string;
	    activeOrderTotal?: number;
	    activeOrderStatus?: string;
	
	    static createFrom(source: any = {}) {
	        return new DiningSessionDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.tableId = source["tableId"];
	        this.guestCount = source["guestCount"];
	        this.serviceMode = source["serviceMode"];
	        this.status = source["status"];
	        this.openedAt = source["openedAt"];
	        this.note = source["note"];
	        this.cookingOrderCount = source["cookingOrderCount"];
	        this.readyOrderCount = source["readyOrderCount"];
	        this.activeOrderId = source["activeOrderId"];
	        this.activeOrderTotal = source["activeOrderTotal"];
	        this.activeOrderStatus = source["activeOrderStatus"];
	    }
	}
	export class DiningTableDTO {
	    id: string;
	    areaId: string;
	    code: string;
	    name: string;
	    capacity: number;
	    sortOrder: number;
	    status: number;
	    qrToken?: string;
	    occupied: boolean;
	    floorStatus: string;
	    openSession?: DiningSessionDTO;
	
	    static createFrom(source: any = {}) {
	        return new DiningTableDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.areaId = source["areaId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.capacity = source["capacity"];
	        this.sortOrder = source["sortOrder"];
	        this.status = source["status"];
	        this.qrToken = source["qrToken"];
	        this.occupied = source["occupied"];
	        this.floorStatus = source["floorStatus"];
	        this.openSession = this.convertValues(source["openSession"], DiningSessionDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DiningTableListDTO {
	    items: DiningTableDTO[];
	
	    static createFrom(source: any = {}) {
	        return new DiningTableListDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], DiningTableDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DraftMenuDTO {
	    schemaVersion: number;
	    storeId: string;
	    categories: any;
	
	    static createFrom(source: any = {}) {
	        return new DraftMenuDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.schemaVersion = source["schemaVersion"];
	        this.storeId = source["storeId"];
	        this.categories = source["categories"];
	    }
	}
	export class HandoverCandidateDTO {
	    id: string;
	    username: string;
	    displayName: string;
	
	    static createFrom(source: any = {}) {
	        return new HandoverCandidateDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.username = source["username"];
	        this.displayName = source["displayName"];
	    }
	}
	export class HandoverShiftInput {
	    successorUserId: string;
	    actualCashAmount: number;
	    note?: string;
	
	    static createFrom(source: any = {}) {
	        return new HandoverShiftInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.successorUserId = source["successorUserId"];
	        this.actualCashAmount = source["actualCashAmount"];
	        this.note = source["note"];
	    }
	}
	export class HandoverShiftResultDTO {
	    closedShift: ShiftDTO;
	    openedShift: ShiftDTO;
	
	    static createFrom(source: any = {}) {
	        return new HandoverShiftResultDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.closedShift = this.convertValues(source["closedShift"], ShiftDTO);
	        this.openedShift = this.convertValues(source["openedShift"], ShiftDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ListAdminRolesInput {
	    keyword: string;
	    status: number;
	    page: number;
	    pageSize: number;
	
	    static createFrom(source: any = {}) {
	        return new ListAdminRolesInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.keyword = source["keyword"];
	        this.status = source["status"];
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	    }
	}
	export class ListAdminUsersInput {
	    keyword: string;
	    status: number;
	    page: number;
	    pageSize: number;
	
	    static createFrom(source: any = {}) {
	        return new ListAdminUsersInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.keyword = source["keyword"];
	        this.status = source["status"];
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	    }
	}
	export class ListShiftsInput {
	    status?: string;
	    page: number;
	    pageSize: number;
	
	    static createFrom(source: any = {}) {
	        return new ListShiftsInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.status = source["status"];
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	    }
	}
	export class ListTenantsInput {
	    keyword: string;
	    status: number;
	    page: number;
	    pageSize: number;
	
	    static createFrom(source: any = {}) {
	        return new ListTenantsInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.keyword = source["keyword"];
	        this.status = source["status"];
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	    }
	}
	export class LoginInput {
	    username: string;
	    password: string;
	    deviceId?: string;
	
	    static createFrom(source: any = {}) {
	        return new LoginInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.username = source["username"];
	        this.password = source["password"];
	        this.deviceId = source["deviceId"];
	    }
	}
	export class LoginPreferencesDTO {
	    remember: boolean;
	    baseURL: string;
	    username: string;
	    password: string;
	
	    static createFrom(source: any = {}) {
	        return new LoginPreferencesDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.remember = source["remember"];
	        this.baseURL = source["baseURL"];
	        this.username = source["username"];
	        this.password = source["password"];
	    }
	}
	
	
	export class MenuPublicationSummaryDTO {
	    id: string;
	    storeId: string;
	    version: number;
	    idempotencyKey: string;
	    snapshotSha256: string;
	    publishedBy?: string;
	    platformPublishedBy?: string;
	    // Go type: time
	    publishedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new MenuPublicationSummaryDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.storeId = source["storeId"];
	        this.version = source["version"];
	        this.idempotencyKey = source["idempotencyKey"];
	        this.snapshotSha256 = source["snapshotSha256"];
	        this.publishedBy = source["publishedBy"];
	        this.platformPublishedBy = source["platformPublishedBy"];
	        this.publishedAt = this.convertValues(source["publishedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class MenuPublicationPageDTO {
	    items: MenuPublicationSummaryDTO[];
	    page: number;
	    pageSize: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new MenuPublicationPageDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], MenuPublicationSummaryDTO);
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.total = source["total"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class OpenDiningSessionInput {
	    guestCount: number;
	    serviceMode: string;
	    note?: string;
	
	    static createFrom(source: any = {}) {
	        return new OpenDiningSessionInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.guestCount = source["guestCount"];
	        this.serviceMode = source["serviceMode"];
	        this.note = source["note"];
	    }
	}
	export class OpenShiftInput {
	    drawerId: string;
	    openingFloatAmount: number;
	    note?: string;
	
	    static createFrom(source: any = {}) {
	        return new OpenShiftInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.drawerId = source["drawerId"];
	        this.openingFloatAmount = source["openingFloatAmount"];
	        this.note = source["note"];
	    }
	}
	export class OrderDTO {
	    id: string;
	    totalAmount: number;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new OrderDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.totalAmount = source["totalAmount"];
	        this.status = source["status"];
	    }
	}
	export class OrderLineDTO {
	    id: string;
	    productName: string;
	    skuName: string;
	    quantity: number;
	    amount: number;
	    note?: string;
	
	    static createFrom(source: any = {}) {
	        return new OrderLineDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.productName = source["productName"];
	        this.skuName = source["skuName"];
	        this.quantity = source["quantity"];
	        this.amount = source["amount"];
	        this.note = source["note"];
	    }
	}
	export class OrderDetailDTO {
	    id: string;
	    orderNo: string;
	    status: string;
	    totalAmount: number;
	    items: OrderLineDTO[];
	
	    static createFrom(source: any = {}) {
	        return new OrderDetailDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.orderNo = source["orderNo"];
	        this.status = source["status"];
	        this.totalAmount = source["totalAmount"];
	        this.items = this.convertValues(source["items"], OrderLineDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class PaymentDTO {
	    id: string;
	    orderId: string;
	    amount: number;
	    receivedAmount: number;
	    changeAmount: number;
	    status: string;
	
	    static createFrom(source: any = {}) {
	        return new PaymentDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.orderId = source["orderId"];
	        this.amount = source["amount"];
	        this.receivedAmount = source["receivedAmount"];
	        this.changeAmount = source["changeAmount"];
	        this.status = source["status"];
	    }
	}
	export class PlatformMenuDTO {
	    id: string;
	    parentId?: string;
	    code: string;
	    name: string;
	    route?: string;
	    icon?: string;
	    permissionCode?: string;
	    type: string;
	    sortOrder: number;
	    visible: boolean;
	    audience?: string;
	    children?: PlatformMenuDTO[];
	
	    static createFrom(source: any = {}) {
	        return new PlatformMenuDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.parentId = source["parentId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.route = source["route"];
	        this.icon = source["icon"];
	        this.permissionCode = source["permissionCode"];
	        this.type = source["type"];
	        this.sortOrder = source["sortOrder"];
	        this.visible = source["visible"];
	        this.audience = source["audience"];
	        this.children = this.convertValues(source["children"], PlatformMenuDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class PlatformPermissionOptionDTO {
	    id: string;
	    code: string;
	    name: string;
	    module: string;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new PlatformPermissionOptionDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.module = source["module"];
	        this.description = source["description"];
	    }
	}
	export class QuickSaleItem {
	    skuId: string;
	    quantity: number;
	    note?: string;
	
	    static createFrom(source: any = {}) {
	        return new QuickSaleItem(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.skuId = source["skuId"];
	        this.quantity = source["quantity"];
	        this.note = source["note"];
	    }
	}
	export class QuickSaleInput {
	    publicationId: string;
	    items: QuickSaleItem[];
	    guestCount: number;
	    note?: string;
	    shiftId: string;
	    expectedAmount: number;
	    receivedAmount: number;
	
	    static createFrom(source: any = {}) {
	        return new QuickSaleInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.publicationId = source["publicationId"];
	        this.items = this.convertValues(source["items"], QuickSaleItem);
	        this.guestCount = source["guestCount"];
	        this.note = source["note"];
	        this.shiftId = source["shiftId"];
	        this.expectedAmount = source["expectedAmount"];
	        this.receivedAmount = source["receivedAmount"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class QuickSaleResultDTO {
	    order: OrderDTO;
	    payment: PaymentDTO;
	    idempotencyKey: string;
	
	    static createFrom(source: any = {}) {
	        return new QuickSaleResultDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.order = this.convertValues(source["order"], OrderDTO);
	        this.payment = this.convertValues(source["payment"], PaymentDTO);
	        this.idempotencyKey = source["idempotencyKey"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RestaurantStoreDTO {
	    id: string;
	    code: string;
	    name: string;
	    timezone?: string;
	    businessDayCutoff?: string;
	    status: number;
	
	    static createFrom(source: any = {}) {
	        return new RestaurantStoreDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.timezone = source["timezone"];
	        this.businessDayCutoff = source["businessDayCutoff"];
	        this.status = source["status"];
	    }
	}
	export class UserDTO {
	    id: string;
	    tenantId: string;
	    username: string;
	    displayName: string;
	
	    static createFrom(source: any = {}) {
	        return new UserDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.tenantId = source["tenantId"];
	        this.username = source["username"];
	        this.displayName = source["displayName"];
	    }
	}
	export class SessionDTO {
	    user: UserDTO;
	    storeId?: string;
	    tenantId?: string;
	    kind?: string;
	    authenticated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SessionDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.user = this.convertValues(source["user"], UserDTO);
	        this.storeId = source["storeId"];
	        this.tenantId = source["tenantId"];
	        this.kind = source["kind"];
	        this.authenticated = source["authenticated"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ShiftCashSummaryDTO {
	    openingFloatAmount: number;
	    cashSalesAmount: number;
	    cashRefundAmount: number;
	    cashInAmount: number;
	    cashOutAmount: number;
	    cashDropAmount: number;
	    expectedCashAmount: number;
	
	    static createFrom(source: any = {}) {
	        return new ShiftCashSummaryDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.openingFloatAmount = source["openingFloatAmount"];
	        this.cashSalesAmount = source["cashSalesAmount"];
	        this.cashRefundAmount = source["cashRefundAmount"];
	        this.cashInAmount = source["cashInAmount"];
	        this.cashOutAmount = source["cashOutAmount"];
	        this.cashDropAmount = source["cashDropAmount"];
	        this.expectedCashAmount = source["expectedCashAmount"];
	    }
	}
	
	export class ShiftDetailDTO {
	    id: string;
	    tenantId?: string;
	    storeId: string;
	    drawerId: string;
	    shiftNo: string;
	    status: string;
	    openedBy?: string;
	    platformOpenedBy?: string;
	    // Go type: time
	    openedAt: any;
	    openingFloatAmount: number;
	    closedBy?: string;
	    platformClosedBy?: string;
	    // Go type: time
	    closedAt?: any;
	    expectedCashAmount?: number;
	    actualCashAmount?: number;
	    varianceAmount?: number;
	    note?: string;
	    summary: ShiftCashSummaryDTO;
	    movements: CashMovementDTO[];
	
	    static createFrom(source: any = {}) {
	        return new ShiftDetailDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.tenantId = source["tenantId"];
	        this.storeId = source["storeId"];
	        this.drawerId = source["drawerId"];
	        this.shiftNo = source["shiftNo"];
	        this.status = source["status"];
	        this.openedBy = source["openedBy"];
	        this.platformOpenedBy = source["platformOpenedBy"];
	        this.openedAt = this.convertValues(source["openedAt"], null);
	        this.openingFloatAmount = source["openingFloatAmount"];
	        this.closedBy = source["closedBy"];
	        this.platformClosedBy = source["platformClosedBy"];
	        this.closedAt = this.convertValues(source["closedAt"], null);
	        this.expectedCashAmount = source["expectedCashAmount"];
	        this.actualCashAmount = source["actualCashAmount"];
	        this.varianceAmount = source["varianceAmount"];
	        this.note = source["note"];
	        this.summary = this.convertValues(source["summary"], ShiftCashSummaryDTO);
	        this.movements = this.convertValues(source["movements"], CashMovementDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ShiftPageDTO {
	    items: ShiftDTO[];
	    page: number;
	    pageSize: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new ShiftPageDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], ShiftDTO);
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.total = source["total"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class StoreDTO {
	    storeId: string;
	    code: string;
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new StoreDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.storeId = source["storeId"];
	        this.code = source["code"];
	        this.name = source["name"];
	    }
	}
	
	export class StoreSKUOverrideInput {
	    priceAmount?: number;
	    isAvailable?: boolean;
	
	    static createFrom(source: any = {}) {
	        return new StoreSKUOverrideInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.priceAmount = source["priceAmount"];
	        this.isAvailable = source["isAvailable"];
	    }
	}
	export class StoreSettingsDTO {
	    id: string;
	    tenantId: string;
	    code: string;
	    name: string;
	    timezone: string;
	    businessDayCutoff: string;
	    businessHoursStart: string;
	    businessHoursEnd: string;
	    status: number;
	    // Go type: time
	    updatedAt: any;
	
	    static createFrom(source: any = {}) {
	        return new StoreSettingsDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.tenantId = source["tenantId"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.timezone = source["timezone"];
	        this.businessDayCutoff = source["businessDayCutoff"];
	        this.businessHoursStart = source["businessHoursStart"];
	        this.businessHoursEnd = source["businessHoursEnd"];
	        this.status = source["status"];
	        this.updatedAt = this.convertValues(source["updatedAt"], null);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TableSaleInput {
	    orderType: string;
	    sessionId: string;
	    publicationId: string;
	    items: QuickSaleItem[];
	    guestCount: number;
	    note?: string;
	    expectedAmount: number;
	    activeOrderId?: string;
	    activeOrderTotal: number;
	    shiftId?: string;
	    receivedAmount: number;
	    pay: boolean;
	
	    static createFrom(source: any = {}) {
	        return new TableSaleInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.orderType = source["orderType"];
	        this.sessionId = source["sessionId"];
	        this.publicationId = source["publicationId"];
	        this.items = this.convertValues(source["items"], QuickSaleItem);
	        this.guestCount = source["guestCount"];
	        this.note = source["note"];
	        this.expectedAmount = source["expectedAmount"];
	        this.activeOrderId = source["activeOrderId"];
	        this.activeOrderTotal = source["activeOrderTotal"];
	        this.shiftId = source["shiftId"];
	        this.receivedAmount = source["receivedAmount"];
	        this.pay = source["pay"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TenantDTO {
	    id: string;
	    code: string;
	    name: string;
	    status: number;
	
	    static createFrom(source: any = {}) {
	        return new TenantDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.code = source["code"];
	        this.name = source["name"];
	        this.status = source["status"];
	    }
	}
	export class TenantPageDTO {
	    items: TenantDTO[];
	    page: number;
	    pageSize: number;
	    total: number;
	
	    static createFrom(source: any = {}) {
	        return new TenantPageDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.items = this.convertValues(source["items"], TenantDTO);
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	        this.total = source["total"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class UpdateAdminDepartmentInput {
	    name: string;
	    parentId: string;
	    sortOrder: number;
	    remark: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateAdminDepartmentInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.parentId = source["parentId"];
	        this.sortOrder = source["sortOrder"];
	        this.remark = source["remark"];
	    }
	}
	export class UpdateAdminRoleInput {
	    name: string;
	    dataScope: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateAdminRoleInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.dataScope = source["dataScope"];
	    }
	}
	export class UpdateAdminUserInput {
	    displayName: string;
	    phone: string;
	    departmentId: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateAdminUserInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.displayName = source["displayName"];
	        this.phone = source["phone"];
	        this.departmentId = source["departmentId"];
	    }
	}
	export class UpdateCashDrawerInput {
	    name: string;
	    deviceId: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateCashDrawerInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.deviceId = source["deviceId"];
	    }
	}
	export class UpdatePlatformMenuInput {
	    name: string;
	    route?: string;
	    icon?: string;
	    parentId?: string;
	    menuType: string;
	    sortOrder: number;
	    visible: boolean;
	    permissionCode?: string;
	    audience: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdatePlatformMenuInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.route = source["route"];
	        this.icon = source["icon"];
	        this.parentId = source["parentId"];
	        this.menuType = source["menuType"];
	        this.sortOrder = source["sortOrder"];
	        this.visible = source["visible"];
	        this.permissionCode = source["permissionCode"];
	        this.audience = source["audience"];
	    }
	}
	export class UpdateRestaurantInput {
	    name: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateRestaurantInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	    }
	}
	export class UpdateStoreSettingsInput {
	    name: string;
	    timezone: string;
	    businessDayCutoff: string;
	    businessHoursStart: string;
	    businessHoursEnd: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateStoreSettingsInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.timezone = source["timezone"];
	        this.businessDayCutoff = source["businessDayCutoff"];
	        this.businessHoursStart = source["businessHoursStart"];
	        this.businessHoursEnd = source["businessHoursEnd"];
	    }
	}

}

export namespace struct { Keyword string "json:\"keyword\""; Page int "json:\"page\""; PageSize int "json:\"pageSize\"" } {
	
	export class  {
	    keyword: string;
	    page: number;
	    pageSize: number;
	
	    static createFrom(source: any = {}) {
	        return new (source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.keyword = source["keyword"];
	        this.page = source["page"];
	        this.pageSize = source["pageSize"];
	    }
	}

}

