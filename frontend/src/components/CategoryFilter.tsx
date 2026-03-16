import { Category } from "@/lib/types";
import { getCategoryLabel } from "@/lib/utils";

const categories: (Category | "all")[] = [
  "all",
  "food_drink",
  "outdoors",
  "nightlife",
  "sports",
  "arts",
  "other",
];

interface CategoryFilterProps {
  selected: string;
  onSelect: (category: string) => void;
}

export default function CategoryFilter({
  selected,
  onSelect,
}: CategoryFilterProps) {
  return (
    <div className="flex gap-2 overflow-x-auto pb-2 scrollbar-hide">
      {categories.map((cat) => (
        <button
          key={cat}
          onClick={() => onSelect(cat === "all" ? "" : cat)}
          className={`whitespace-nowrap px-4 py-2 rounded-full text-sm font-medium transition ${
            (cat === "all" && selected === "") || cat === selected
              ? "bg-orange-600 text-white"
              : "bg-gray-100 text-gray-600 hover:bg-gray-200"
          }`}
        >
          {cat === "all" ? "🔥 All" : getCategoryLabel(cat)}
        </button>
      ))}
    </div>
  );
}
