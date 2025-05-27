import { ContentMolecule } from "../types/content";
import MyContentAtom from "./MyContentAtom";

interface MyContentMoleculeProps {
    index: number,
    molecule: ContentMolecule;
};

function MyContentMolecule( props: MyContentMoleculeProps ) {
    const {index, molecule} = props;

    return (
        <div className="flex flex-col gap-y-2">
            <div className="flex flex-col gap-y-1">
                <span className="block text-xs md:text-sm font-semibold">{ molecule.heading.text }</span>
                <p className="text-xs md:text-sm mb-2">{ molecule.subheading.text }</p>
            </div>
            <div className="flex flex-col gap-y-4">
                {molecule.atoms.map((atom, index) => <MyContentAtom key={index} {...{index, atom}}/>)}
            </div>
        </div>
    );
};

export default MyContentMolecule;