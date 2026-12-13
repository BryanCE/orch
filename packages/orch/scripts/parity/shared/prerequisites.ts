import { allAdapters } from "../../../src/adapters/registry.ts";
import { bindingPrerequisites, posix,everywhere,installCommand,repickCommand,signedOutFix,PREREQUISITES } from "../../../src/shared/prerequisites.ts";
import { call,printCalls } from "../calls.ts";
printCalls([call("bindingPrerequisites",(adapters)=>bindingPrerequisites(adapters).map(({command})=>command),allAdapters()),call("posix",posix,"install"),call("everywhere",everywhere,"install"),call("installCommand",installCommand,PREREQUISITES.bun,false,"linux"),call("installCommand",installCommand,PREREQUISITES.bun,true,"linux"),call("installCommand",installCommand,undefined,false,"windows"),call("repickCommand",repickCommand,"pi"),call("signedOutFix",signedOutFix,"pi",null),call("signedOutFix",signedOutFix,"pi","login")]);
