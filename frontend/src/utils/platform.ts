// usePlatform.ts
import { System } from "@wailsio/runtime";

export const usePlatform = ()  =>{
  const isMac = System.IsMac();
  const isWin = System.IsWindows();
  const isLinux = System.IsLinux();
  return { isMac, isWin, isLinux };
}
