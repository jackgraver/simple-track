// A day (Ymd, src/utils/day.ts) is a label, not a moment: `new Date(day)` reads it as UTC midnight,
// the day before west of it. Uses types, so a timestamp in a `string` isn't reported.

const PARSE = "This reads a day as a moment. Use parseYmd, addDays, daysBetween or formatYmd (~/utils/day).";
const FORMAT = "toISOString() gives the UTC day. Use todayYmd (~/utils/today) for today, or localYmd (~/utils/day).";

const DAY_LITERAL = /^\d{4}-\d{2}-\d{2}$/;

/** Ymd's structure, as the checker has it: `${number}-${number}-${number}`. The alias name is lost in unions. */
function isDayType(type) {
    if (type.isUnion()) return type.types.some(isDayType);
    if (type.isStringLiteral()) return DAY_LITERAL.test(type.value);
    return type.texts?.join("|") === "|-|-|";
}

const isDateGlobal = (node) => node.type === "Identifier" && node.name === "Date";
const isCallTo = (node, method) =>
    node.type === "CallExpression" &&
    node.callee.type === "MemberExpression" &&
    node.callee.property.type === "Identifier" &&
    node.callee.property.name === method;
const isLiteral = (node, value) => node?.type === "Literal" && node.value === value;

/** `${day}T00:00:00`: a day with a time added. */
const isDayWithTime = (node) =>
    node.type === "TemplateLiteral" && node.quasis[0].value.raw === "" && /^T\d\d:/.test(node.quasis[1]?.value.raw ?? "");

export default {
    meta: { type: "problem", schema: [], messages: { parse: PARSE, format: FORMAT } },
    create(context) {
        const { program, esTreeNodeToTSNodeMap } = context.sourceCode.parserServices ?? {};
        if (!program) throw new Error("day/no-day-as-moment needs type information (parserOptions.projectService)");
        const checker = program.getTypeChecker();
        const isDay = (node) => isDayWithTime(node) || isDayType(checker.getTypeAtLocation(esTreeNodeToTSNodeMap.get(node)));
        const checkParse = (node) => {
            if (node.arguments.length === 1 && node.arguments[0].type !== "SpreadElement" && isDay(node.arguments[0])) {
                context.report({ node, messageId: "parse" });
            }
        };
        return {
            NewExpression(node) {
                if (isDateGlobal(node.callee)) checkParse(node);
            },
            CallExpression(node) {
                if (isCallTo(node, "parse") && isDateGlobal(node.callee.object)) return checkParse(node);
                const cut =
                    ((isCallTo(node, "slice") || isCallTo(node, "substring")) && isLiteral(node.arguments[0], 0) && isLiteral(node.arguments[1], 10)) ||
                    (isCallTo(node, "split") && isLiteral(node.arguments[0], "T"));
                if (cut && isCallTo(node.callee.object, "toISOString")) context.report({ node, messageId: "format" });
            },
        };
    },
};
