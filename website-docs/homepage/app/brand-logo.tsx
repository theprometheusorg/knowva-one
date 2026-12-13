import Image from "next/image";
import { homeAssets } from "../../shared/header";

export function BrandLogo({ priority = false }: { priority?: boolean }) {
  return <span className="wk-logo"><Image src={`${homeAssets}/brand/knowva-one.png`} alt="Knowva One" width={904} height={208} priority={priority} /></span>;
}
