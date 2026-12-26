import { ContentMolecule } from "../types/content";
import MyContentAtom from "./MyContentAtom";

interface MyContentMoleculeProps {
    molecule: ContentMolecule;
};

function MyContentMolecule( props: MyContentMoleculeProps ) {
    const {molecule} = props;

    let subheadingHTML;
    if (!molecule.subheading.link) {
        subheadingHTML = <time className="text-xs md:text-sm font-normal leading-none text-gray-500">
            {molecule?.subheading?.text}
        </time>;
    } else {
        subheadingHTML = <a
            href={ molecule?.subheading?.link }
            target="_blank"
            rel="noopener noreferrer"
            className="text-xs md:text-sm font-normal leading-none"
        >
                { molecule?.subheading?.text }
        </a>;
    }

    return (
        <div className="flex flex-col gap-y-2">
            <div hidden={molecule.heading.text === "" && molecule.subheading.text === ""} className="flex flex-col">
                <span hidden={molecule.heading.text === ""} className="block text-xs md:text-sm font-semibold">{ molecule.heading.text }</span>
                {subheadingHTML}
            </div>
            <div className="flex flex-col gap-y-4">
                {molecule.atoms?.map((atom, index) => <MyContentAtom key={index} {...{atom}}/>)}
            </div>
        </div>
    );
};

export default MyContentMolecule;