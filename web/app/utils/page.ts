export function useNavigationView() {
  return useState<"grid" | "list">("navigation-view", () => "grid");
}
