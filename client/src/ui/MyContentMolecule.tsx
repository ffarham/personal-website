import { ContentMolecule } from "../types/content";
import MyContentAtom from "./MyContentAtom";

interface MyContentMoleculeProps {
    molecule: ContentMolecule;
};

function MyContentMolecule( props: MyContentMoleculeProps ) {
    const {molecule} = props;

    return (
        <div className="flex flex-col gap-y-2">
            <div hidden={molecule.heading.text === "" && molecule.subheading.text === ""} className="flex flex-col gap-y-1">
                <span hidden={molecule.heading.text === ""} className="block text-xs md:text-sm font-semibold">{ molecule.heading.text }</span>
                <p hidden={molecule.subheading.text === ""} className="text-xs md:text-sm mb-2">{ molecule.subheading.text }</p>
            </div>
            <div className="flex flex-col gap-y-4">
                {molecule.atoms.map((atom, index) => <MyContentAtom key={index} {...{atom}}/>)}
            </div>
        </div>
    );
};

export default MyContentMolecule;