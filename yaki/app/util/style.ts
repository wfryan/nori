export function cssVar(varName: string): string {
    return getComputedStyle(document.documentElement).getPropertyValue(varName);
}
