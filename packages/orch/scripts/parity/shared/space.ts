import { spaceOfIn, spaceName, sameSpace, withinSpaceCeiling, scopeToSpace } from "../../../src/shared/space.ts";
import { call, printCalls } from "../calls.ts";
const views=new Map<string, import("../../../src/protocol/shapes/fleet.ts").AgentView>();
const lookup=spaceOfIn(views);
const items=[{key:"a"},{key:"b"},{key:"c"}];
const itemSpace=(key:string|null|undefined):string|null=>key==="a"?"one":null;
printCalls([
 call("spaceOfIn",lookup,"a"),call("spaceOfIn",lookup,null),
 call("spaceName",spaceName,"id",{"id":"name"}),call("spaceName",spaceName,"id",{}),call("spaceName",spaceName,null,{}),
 call("sameSpace",sameSpace,"a","a"),call("sameSpace",sameSpace,null,"a"),
 call("withinSpaceCeiling",withinSpaceCeiling,"a",null),call("withinSpaceCeiling",withinSpaceCeiling,"a","b"),
 call("scopeToSpace",scopeToSpace,itemSpace,items,(item:{key:string})=>item.key,"one",{all:false}),
 call("scopeToSpace",scopeToSpace,itemSpace,items,(item:{key:string})=>item.key,"one",{all:true}),
]);
