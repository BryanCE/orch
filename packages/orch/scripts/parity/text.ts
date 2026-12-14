import { firstNonEmptyText, isNameUnderAny, nonEmpty, textValue, truncate, truncateOptional } from "../../src/text.ts";
import { call, printCalls } from "./calls.ts";

printCalls([
  call("nonEmpty", nonEmpty, ""),
  call("nonEmpty", nonEmpty, "value"),
  call("textValue", textValue, "  value  "),
  call("textValue", textValue, " \t "),
  call("textValue", textValue, 3),
  call("truncate", truncate, "abcdef", 6),
  call("truncate", truncate, "abcdef", 2),
  call("truncate", truncate, "abcdef", 5),
  call("truncate", truncate, "café", 3),
  call("truncate", truncate, "abc\u{1F600}defg", 7),
  call("truncateOptional", truncateOptional, "  café  ", 4),
  call("truncateOptional", truncateOptional, null, 4),
  call("firstNonEmptyText", firstNonEmptyText),
  call("firstNonEmptyText", firstNonEmptyText, "", null, "hello", "later"),
  call("isNameUnderAny", isNameUnderAny, "a", ["a", "c"], "/"),
  call("isNameUnderAny", isNameUnderAny, "a/b", ["a", "c"], "/"),
  call("isNameUnderAny", isNameUnderAny, "ab", ["a", "c"], "/"),
]);
