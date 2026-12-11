import { z } from "zod";

export const nonBlank = z.string().refine((value) => value.trim().length > 0, "must not be blank");

export const optionalText = z.string().transform((value) => value.length === 0 ? undefined : value).optional();
