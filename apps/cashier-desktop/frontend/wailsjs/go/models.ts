export namespace main {
	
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
	export class CashDrawerDTO {
	    id: string;
	    storeId: string;
	    code: string;
	    name: string;
	    deviceId: string;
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
	        this.status = source["status"];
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
	
	    static createFrom(source: any = {}) {
	        return new CashierDataDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.me = this.convertValues(source["me"], MeDTO);
	        this.permissions = source["permissions"];
	        this.menu = this.convertValues(source["menu"], MenuPublicationDTO);
	        this.cashDrawers = this.convertValues(source["cashDrawers"], CashDrawerDTO);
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
	export class CreateAdminUserInput {
	    username: string;
	    displayName: string;
	    phone: string;
	    password: string;
	    roleIds: string[];
	    storeIds: string[];
	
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
	export class LoginInput {
	    tenantCode: string;
	    username: string;
	    password: string;
	    deviceId?: string;
	
	    static createFrom(source: any = {}) {
	        return new LoginInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tenantCode = source["tenantCode"];
	        this.username = source["username"];
	        this.password = source["password"];
	        this.deviceId = source["deviceId"];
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
	    authenticated: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SessionDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.user = this.convertValues(source["user"], UserDTO);
	        this.storeId = source["storeId"];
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
	export class ShiftDTO {
	    id: string;
	    storeId: string;
	    drawerId: string;
	    shiftNo: string;
	    status: string;
	    openingFloatAmount: number;
	
	    static createFrom(source: any = {}) {
	        return new ShiftDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.storeId = source["storeId"];
	        this.drawerId = source["drawerId"];
	        this.shiftNo = source["shiftNo"];
	        this.status = source["status"];
	        this.openingFloatAmount = source["openingFloatAmount"];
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
	export class UpdateAdminUserInput {
	    displayName: string;
	    phone: string;
	
	    static createFrom(source: any = {}) {
	        return new UpdateAdminUserInput(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.displayName = source["displayName"];
	        this.phone = source["phone"];
	    }
	}

}

