import { viewForKey,addressOf,indexPresenceById } from "../../../src/shared/lookup.ts";
import { call,printCalls } from "../calls.ts";
const v={id:"agent",environment:{}} as never; const p={key:"pane"} as never;
printCalls([call("viewForKey",viewForKey,new Map([["pane",v]]),"pane"),call("viewForKey",viewForKey,new Map(),"missing"),call("addressOf",addressOf,v,new Map([["agent",p]])),call("indexPresenceById",indexPresenceById,[p])]);
